package database

import (
	"FumiServer/internal/models"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidMemberIDs = errors.New("одного з учасників не існує")
	ErrNotGroupChat     = errors.New("дія доступна лише для групових чатів")
	ErrNotAllowed       = errors.New("вилучати учасників може лише власник групи")
)

func GetUserChats(ctx context.Context, db *pgxpool.Pool, userID string) ([]models.ChatItem, error) {
	const query = `
		SELECT
			c.id,
			c.type,
			COALESCE(
				CASE WHEN c.type = 'direct' THEN peer.name ELSE c.name END,
				'Чат'
			) AS chat_name,
			COALESCE(peer.id::text, '') AS peer_id,
			COALESCE(peer.avatar_url, '') AS avatar_url,
			COALESCE(lm.payload, '') AS last_message,
			lm.created_at AS last_message_time,
			COALESCE(
				lm.sender_id != $1 AND (cm.last_read_message_id IS NULL OR lm.id > cm.last_read_message_id),
				false
			) AS has_unread,
			c.study_group IS NOT NULL AS is_study_group
		FROM chats c
		JOIN chat_members cm ON c.id = cm.chat_id AND cm.user_id = $1
		LEFT JOIN LATERAL (
			SELECT u.id, ` + displayName + ` AS name, u.avatar_url
			FROM chat_members cm_peer
			JOIN users u ON u.id = cm_peer.user_id
			WHERE cm_peer.chat_id = c.id AND cm_peer.user_id != $1
			LIMIT 1
		) peer ON c.type = 'direct'
		LEFT JOIN LATERAL (
			SELECT id, sender_id, payload, created_at
			FROM messages
			WHERE chat_id = c.id
			ORDER BY id DESC
			LIMIT 1
		) lm ON true
		ORDER BY lm.id DESC NULLS LAST, c.created_at DESC;
	`

	rows, err := db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := make([]models.ChatItem, 0)
	for rows.Next() {
		var item models.ChatItem
		var lastMessageTime *time.Time

		if err := rows.Scan(
			&item.ID, &item.Type, &item.Name, &item.PeerID, &item.AvatarURL,
			&item.LastMessage, &lastMessageTime, &item.HasUnread, &item.IsStudyGroup,
		); err != nil {
			return nil, err
		}

		if lastMessageTime != nil {
			item.LastMessageTime = lastMessageTime.UnixMilli()
		}

		chats = append(chats, item)
	}

	return chats, rows.Err()
}

func MarkChatAsRead(ctx context.Context, db *pgxpool.Pool, chatID, userID, lastMessageID string) error {
	const query = `
		UPDATE chat_members
		SET last_read_message_id = $3
		WHERE chat_id = $1
		  AND user_id = $2
		  AND (last_read_message_id IS NULL OR last_read_message_id < $3);
	`

	_, err := db.Exec(ctx, query, chatID, userID, lastMessageID)
	return err
}

func GetChatMemberIDs(ctx context.Context, db *pgxpool.Pool, chatID string) ([]string, error) {
	const query = `SELECT user_id FROM chat_members WHERE chat_id = $1;`
	rows, err := db.Query(ctx, query, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]string, 0)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		members = append(members, userID)
	}

	return members, rows.Err()
}

func IsChatMember(ctx context.Context, db *pgxpool.Pool, chatID, userID string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM chat_members WHERE chat_id = $1 AND user_id = $2);`
	var exists bool
	err := db.QueryRow(ctx, query, chatID, userID).Scan(&exists)
	return exists, err
}

func CreateGroupChat(ctx context.Context, db *pgxpool.Pool, creatorID, name string, memberIDs []string) (*models.GroupChatResponse, error) {
	chatID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `INSERT INTO chats (id, type, name) VALUES ($1, 'group', $2);`, chatID, name); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO chat_members (chat_id, user_id, role) VALUES ($1, $2, 'owner');`, chatID, creatorID); err != nil {
		return nil, err
	}

	const addMember = `
		INSERT INTO chat_members (chat_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (chat_id, user_id) DO NOTHING;
	`
	for _, memberID := range memberIDs {
		if _, err := tx.Exec(ctx, addMember, chatID, memberID); err != nil {
			if isPgError(err, foreignKeyViolation) {
				return nil, ErrInvalidMemberIDs
			}
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &models.GroupChatResponse{
		ID:   chatID.String(),
		Type: "group",
		Name: name,
	}, nil
}

func AddGroupMembers(ctx context.Context, db *pgxpool.Pool, chatID, requesterID string, memberIDs []string) error {
	isStudyGroup, err := isStudyGroupChat(ctx, db, chatID)
	if err != nil {
		return err
	}
	if isStudyGroup {
		return ErrStudyGroupChat
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var chatType string
	var isMember bool
	const checkQuery = `
		SELECT c.type, EXISTS(SELECT 1 FROM chat_members WHERE chat_id = $1 AND user_id = $2)
		FROM chats c
		WHERE c.id = $1;
	`
	if err := tx.QueryRow(ctx, checkQuery, chatID, requesterID).Scan(&chatType, &isMember); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotChatMember
		}
		return err
	}
	if !isMember {
		return ErrNotChatMember
	}
	if chatType != "group" {
		return ErrNotGroupChat
	}

	for _, memberID := range memberIDs {
		const addQuery = `
			INSERT INTO chat_members (chat_id, user_id)
			SELECT $1, $2
			WHERE EXISTS (SELECT 1 FROM users WHERE id = $2)
			ON CONFLICT (chat_id, user_id) DO NOTHING;
		`
		if _, err := tx.Exec(ctx, addQuery, chatID, memberID); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func RemoveGroupMember(ctx context.Context, db *pgxpool.Pool, chatID, requesterID, targetUserID string) (bool, error) {
	isStudyGroup, err := isStudyGroupChat(ctx, db, chatID)
	if err != nil {
		return false, err
	}
	if isStudyGroup {
		return false, ErrStudyGroupChat
	}

	const roleQuery = `
		SELECT c.type, cm.role
		FROM chat_members cm
		JOIN chats c ON c.id = cm.chat_id
		WHERE cm.chat_id = $1 AND cm.user_id = $2;
	`
	var chatType, role string
	err = db.QueryRow(ctx, roleQuery, chatID, requesterID).Scan(&chatType, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotChatMember
	}
	if err != nil {
		return false, err
	}
	if chatType != "group" {
		return false, ErrNotGroupChat
	}

	if requesterID == targetUserID && role == "owner" {
		_, err := db.Exec(ctx, `DELETE FROM chats WHERE id = $1;`, chatID)
		return err == nil, err
	}
	if requesterID != targetUserID && role != "owner" {
		return false, ErrNotAllowed
	}

	_, err = db.Exec(ctx, `DELETE FROM chat_members WHERE chat_id = $1 AND user_id = $2;`, chatID, targetUserID)
	return false, err
}

func GetGroupMembers(ctx context.Context, db *pgxpool.Pool, chatID string) ([]models.GroupMember, error) {
	const query = `
		SELECT u.id, u.username, ` + displayName + ` AS name, COALESCE(u.avatar_url, ''), cm.role
		FROM chat_members cm
		JOIN users u ON u.id = cm.user_id
		WHERE cm.chat_id = $1
		ORDER BY (cm.role = 'owner') DESC, name ASC;
	`
	rows, err := db.Query(ctx, query, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]models.GroupMember, 0)
	for rows.Next() {
		var member models.GroupMember
		if err := rows.Scan(&member.ID, &member.Username, &member.Name, &member.AvatarURL, &member.Role); err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return members, rows.Err()
}

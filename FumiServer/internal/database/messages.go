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
	ErrNotChatMember = errors.New("користувач не є учасником цього чату")
	ErrSameUserChat  = errors.New("не можна створити чат із самим собою")
	ErrUserNotFound  = errors.New("користувача не знайдено")
)

const messagesPageSize = 50

func SaveMessage(ctx context.Context, db *pgxpool.Pool, msg *models.Message) error {
	isMember, err := IsChatMember(ctx, db, msg.ChatID, msg.SenderID)
	if err != nil {
		return err
	}
	if !isMember {
		return ErrNotChatMember
	}

	msg.SenderName, err = GetUserName(ctx, db, msg.SenderID)
	if err != nil {
		return err
	}

	messageID, err := uuid.NewV7()
	if err != nil {
		return err
	}

	const query = `
		INSERT INTO messages (id, chat_id, sender_id, payload, client_msg_id)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''))
		RETURNING created_at;
	`
	var createdAt time.Time
	err = db.QueryRow(ctx, query, messageID, msg.ChatID, msg.SenderID, msg.Payload, msg.ClientMsgID).Scan(&createdAt)
	if err != nil {
		return err
	}

	msg.ID = messageID.String()
	msg.Timestamp = createdAt.UnixMilli()
	return nil
}

func FindMessageByClientID(ctx context.Context, db *pgxpool.Pool, msg *models.Message) (bool, error) {
	const query = `
		SELECT id, created_at FROM messages
		WHERE sender_id = $1 AND client_msg_id = $2;
	`

	var createdAt time.Time
	err := db.QueryRow(ctx, query, msg.SenderID, msg.ClientMsgID).Scan(&msg.ID, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	msg.Timestamp = createdAt.UnixMilli()
	return true, nil
}

func directKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + ":" + b
}

func GetOrCreateDirectChat(ctx context.Context, db *pgxpool.Pool, userA, userB string) (string, error) {
	if userA == userB {
		return "", ErrSameUserChat
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	key := directKey(userA, userB)
	const findQuery = `SELECT id FROM chats WHERE direct_key = $1;`

	var existingChatID string
	err = tx.QueryRow(ctx, findQuery, key).Scan(&existingChatID)
	if err == nil {
		return existingChatID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	newChatID, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	const insertChatQuery = `
		INSERT INTO chats (id, type, name, direct_key)
		VALUES ($1, 'direct', '', $2)
		ON CONFLICT (direct_key) DO NOTHING;
	`
	tag, err := tx.Exec(ctx, insertChatQuery, newChatID, key)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 0 {
		if err := tx.QueryRow(ctx, findQuery, key).Scan(&existingChatID); err != nil {
			return "", err
		}
		return existingChatID, nil
	}

	const insertMembersQuery = `
		INSERT INTO chat_members (chat_id, user_id)
		VALUES ($1, $2), ($1, $3);
	`
	if _, err := tx.Exec(ctx, insertMembersQuery, newChatID, userA, userB); err != nil {
		if isPgError(err, foreignKeyViolation) {
			return "", ErrUserNotFound
		}
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return newChatID.String(), nil
}

func GetMessages(ctx context.Context, db *pgxpool.Pool, chatID, beforeID string) ([]models.Message, error) {
	var rows pgx.Rows
	var err error
	if beforeID != "" {
		const queryBefore = `
			SELECT m.id, m.chat_id, m.sender_id, ` + displayName + `, m.payload, m.created_at, COALESCE(m.client_msg_id, '')
			FROM messages m
			JOIN users u ON m.sender_id = u.id
			WHERE m.chat_id = $1 AND m.id < $2
			ORDER BY m.id DESC
			LIMIT $3;
		`
		rows, err = db.Query(ctx, queryBefore, chatID, beforeID, messagesPageSize)
		if err != nil {
			return nil, err
		}
	} else {
		const queryLatest = `
			SELECT m.id, m.chat_id, m.sender_id, ` + displayName + `, m.payload, m.created_at, COALESCE(m.client_msg_id, '')
			FROM messages m
			JOIN users u ON m.sender_id = u.id
			WHERE m.chat_id = $1
			ORDER BY m.id DESC
			LIMIT $2;
		`
		rows, err = db.Query(ctx, queryLatest, chatID, messagesPageSize)
		if err != nil {
			return nil, err
		}
	}
	defer rows.Close()

	messages := make([]models.Message, 0)
	for rows.Next() {
		msg := models.Message{Type: "chat"}
		var createdAt time.Time
		if err := rows.Scan(&msg.ID, &msg.ChatID, &msg.SenderID, &msg.SenderName, &msg.Payload, &createdAt, &msg.ClientMsgID); err != nil {
			return nil, err
		}
		msg.Timestamp = createdAt.UnixMilli()
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

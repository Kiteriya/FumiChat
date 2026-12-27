package database

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrStudyGroupChat = errors.New("складом чату навчальної групи керує сервер")

func joinStudyGroup(ctx context.Context, tx pgx.Tx, userID, group string) (string, error) {
	newChatID, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	const createChat = `
		INSERT INTO chats (id, type, name, study_group)
		VALUES ($1, 'group', $2, $3)
		ON CONFLICT (study_group) DO NOTHING;
	`
	key := strings.ToUpper(group)
	if _, err := tx.Exec(ctx, createChat, newChatID, group, key); err != nil {
		return "", err
	}

	var chatID, chatName string
	err = tx.QueryRow(ctx, `SELECT id, name FROM chats WHERE study_group = $1;`, key).Scan(&chatID, &chatName)
	if err != nil {
		return "", err
	}

	const addMember = `
		INSERT INTO chat_members (chat_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (chat_id, user_id) DO NOTHING;
	`
	if _, err := tx.Exec(ctx, addMember, chatID, userID); err != nil {
		return "", err
	}

	_, err = tx.Exec(ctx, `UPDATE users SET study_group = $1 WHERE id = $2;`, chatName, userID)
	return chatID, err
}

func ChangeStudyGroup(ctx context.Context, db *pgxpool.Pool, userID, group string) (string, string, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)

	const leaveOldChat = `
		DELETE FROM chat_members cm
		USING chats c
		WHERE c.id = cm.chat_id AND c.study_group IS NOT NULL AND cm.user_id = $1 AND c.study_group <> $2
		RETURNING cm.chat_id;
	`
	oldChatID := ""
	err = tx.QueryRow(ctx, leaveOldChat, userID, strings.ToUpper(group)).Scan(&oldChatID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", "", err
	}

	newChatID, err := joinStudyGroup(ctx, tx, userID, group)
	if err != nil {
		return "", "", err
	}
	return oldChatID, newChatID, tx.Commit(ctx)
}

func isStudyGroupChat(ctx context.Context, db *pgxpool.Pool, chatID string) (bool, error) {
	var result bool
	const query = `SELECT EXISTS(SELECT 1 FROM chats WHERE id = $1 AND study_group IS NOT NULL);`
	err := db.QueryRow(ctx, query, chatID).Scan(&result)
	return result, err
}

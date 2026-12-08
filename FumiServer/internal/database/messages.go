package database

import (
	"FumiServer/internal/models"
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotChatMember = errors.New("user is not a member of this chat")
	ErrSameUserChat  = errors.New("cannot create direct chat with yourself")
)

// Сохранение сообщения с проверкой участия отправителя в чате
func SaveMessage(ctx context.Context, db *pgxpool.Pool, msg *models.Message) error {
	msgID, err := uuid.NewV7()
	if err != nil {
		return err
	}

	const query = `
		INSERT INTO messages (id, chat_id, sender_id, payload)
		SELECT $1, $2, $3, $4
		WHERE EXISTS (
			SELECT 1 FROM chat_members
			WHERE chat_id = $2 AND user_id = $3
		)
		RETURNING created_at;
	`

	var createdAt time.Time
	err = db.QueryRow(ctx, query, msgID, msg.ChatID, msg.SenderID, msg.Payload).Scan(&createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotChatMember
		}
		log.Printf("Failed to save message: %v", err)
		return err
	}

	msg.ID = msgID.String()
	msg.Timestamp = createdAt.UnixMilli()
	return nil
}

// Поиск или создание личного чата между двумя пользователями
func GetOrCreateDirectChat(ctx context.Context, db *pgxpool.Pool, userA, userB string) (string, error) {
	if userA == userB {
		return "", ErrSameUserChat
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	lockKey := userA + ":" + userB
	if userA > userB {
		lockKey = userB + ":" + userA
	}

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, lockKey); err != nil {
		return "", err
	}

	const findQuery = `
		SELECT c.id
		FROM chats c
		JOIN chat_members cm1 ON c.id = cm1.chat_id AND cm1.user_id = $1
		JOIN chat_members cm2 ON c.id = cm2.chat_id AND cm2.user_id = $2
		WHERE c.type = 'direct'
		LIMIT 1;
	`

	var existingChatID uuid.UUID
	err = tx.QueryRow(ctx, findQuery, userA, userB).Scan(&existingChatID)
	if err == nil {
		return existingChatID.String(), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	newChatID, err := uuid.NewV7()
	if err != nil {
		return "", err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO chats (id, type) VALUES ($1, 'direct')`, newChatID); err != nil {
		return "", err
	}

	const insertMembersQuery = `
		INSERT INTO chat_members (chat_id, user_id)
		VALUES ($1, $2), ($1, $3);
	`
	if _, err := tx.Exec(ctx, insertMembersQuery, newChatID, userA, userB); err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return newChatID.String(), nil
}

func GetMessagesByCursor(ctx context.Context, db *pgxpool.Pool, chatID string, beforeID string, limit int) ([]models.Message, error) {
	// Если beforeID пустой, в SQL передается NULL через nullable UUID
	var beforeUUID *uuid.UUID
	if beforeID != "" {
		parsed, err := uuid.Parse(beforeID)
		if err != nil {
			return nil, err
		}
		beforeUUID = &parsed
	}

	chatUUID, err := uuid.Parse(chatID)
	if err != nil {
		return nil, err
	}

	const query = `
		SELECT id, chat_id, sender_id, payload, created_at FROM (
			SELECT id, chat_id, sender_id, payload, created_at
			FROM messages
			WHERE chat_id = $1
			  AND ($2::uuid IS NULL OR id < $2::uuid)
			ORDER BY id DESC
			LIMIT $3
		) sub
		ORDER BY id ASC;
	`

	rows, err := db.Query(ctx, query, chatUUID, beforeUUID, limit)
	if err != nil {
		log.Printf("Failed to query messages by cursor: %v", err)
		return nil, err
	}
	defer rows.Close()

	// Гарантируем инициализацию не-nil среза для отдачи [] в JSON
	messages := make([]models.Message, 0)

	for rows.Next() {
		var (
			id, cID, sID uuid.UUID
			payload      string
			createdAt    time.Time
		)

		if err := rows.Scan(&id, &cID, &sID, &payload, &createdAt); err != nil {
			log.Printf("Failed to scan message row: %v", err)
			return nil, err
		}

		messages = append(messages, models.Message{
			ID:        id.String(),
			Type:      "direct_message",
			ChatID:    cID.String(),
			SenderID:  sID.String(),
			Payload:   payload,
			Timestamp: createdAt.UnixMilli(),
		})
	}

	if err := rows.Err(); err != nil {
		log.Printf("Rows iteration error in messages query: %v", err)
		return nil, err
	}

	return messages, nil
}

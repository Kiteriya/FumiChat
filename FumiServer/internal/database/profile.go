package database

import (
	"FumiServer/internal/models"
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCannotAddSelf = errors.New("cannot add yourself as a friend")

// Выборка данных профиля с автоопределением статуса дружбы
func GetUserProfile(ctx context.Context, db *pgxpool.Pool, currentUserID, targetID string) (*models.UserProfile, error) {
	currUUID, err := uuid.Parse(currentUserID)
	if err != nil {
		return nil, err
	}
	targetUUID, err := uuid.Parse(targetID)
	if err != nil {
		return nil, err
	}

	const query = `
		SELECT u.id, u.username, u.bio, u.avatar_url,
			COALESCE(
				(SELECT 
					CASE 
						WHEN f.status = 'accepted' THEN 'accepted'
						WHEN f.user_id = $1 THEN 'pending_sent'
						ELSE 'pending_received'
					END
				 FROM friends f 
				 WHERE (f.user_id = $1 AND f.friend_id = $2) 
				    OR (f.user_id = $2 AND f.friend_id = $1)
				 LIMIT 1
				), 'none'
			) AS friend_status
		FROM users u
		WHERE u.id = $2;
	`

	var profile models.UserProfile
	var uID uuid.UUID

	err = db.QueryRow(ctx, query, currUUID, targetUUID).Scan(
		&uID, &profile.Username, &profile.Bio, &profile.AvatarURL, &profile.FriendStatus,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		log.Printf("Failed to get user profile: %v", err)
		return nil, err
	}

	profile.ID = uID.String()
	return &profile, nil
}

// Отправка или подтверждение заявки в друзья
func SendFriendRequest(ctx context.Context, db *pgxpool.Pool, userID, targetID string) (string, error) {
	if userID == targetID {
		return "", ErrCannotAddSelf
	}

	uUUID, err := uuid.Parse(userID)
	if err != nil {
		return "", err
	}
	tUUID, err := uuid.Parse(targetID)
	if err != nil {
		return "", err
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	const checkIncoming = `
		SELECT status FROM friends 
		WHERE user_id = $1 AND friend_id = $2;
	`
	var incomingStatus string
	err = tx.QueryRow(ctx, checkIncoming, tUUID, uUUID).Scan(&incomingStatus)

	if err == nil && incomingStatus == "pending" {
		const acceptQuery = `
			UPDATE friends SET status = 'accepted' WHERE user_id = $1 AND friend_id = $2;
		`
		if _, err := tx.Exec(ctx, acceptQuery, tUUID, uUUID); err != nil {
			return "", err
		}

		const insertBack = `
			INSERT INTO friends (user_id, friend_id, status)
			VALUES ($1, $2, 'accepted')
			ON CONFLICT (user_id, friend_id) DO UPDATE SET status = 'accepted';
		`
		if _, err := tx.Exec(ctx, insertBack, uUUID, tUUID); err != nil {
			return "", err
		}

		if err := tx.Commit(ctx); err != nil {
			return "", err
		}
		return "accepted", nil
	}

	const insertQuery = `
		INSERT INTO friends (user_id, friend_id, status)
		VALUES ($1, $2, 'pending')
		ON CONFLICT (user_id, friend_id) DO NOTHING;
	`
	if _, err := tx.Exec(ctx, insertQuery, uUUID, tUUID); err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return "pending_sent", nil
}

// Выборка принятых друзей пользователя
func GetFriendsList(ctx context.Context, db *pgxpool.Pool, userID string) ([]models.UserItem, error) {
	uUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}

	const query = `
		SELECT u.id, u.username
		FROM users u
		JOIN friends f ON f.friend_id = u.id
		WHERE f.user_id = $1 AND f.status = 'accepted'
		ORDER BY u.username ASC;
	`

	rows, err := db.Query(ctx, query, uUUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	friends := make([]models.UserItem, 0)
	for rows.Next() {
		var id uuid.UUID
		var username string
		if err := rows.Scan(&id, &username); err != nil {
			return nil, err
		}
		friends = append(friends, models.UserItem{
			ID:       id.String(),
			Username: username,
		})
	}

	return friends, rows.Err()
}

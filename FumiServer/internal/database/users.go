package database

import (
	"FumiServer/internal/models"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrCannotAddSelf      = errors.New("не можна додати себе в друзі")
	ErrUserExists         = errors.New("логін або пошта вже зайняті")
	ErrInvalidCredentials = errors.New("неправильна пошта або пароль")
)

const displayName = `COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), u.username)`

func CreateUser(ctx context.Context, db *pgxpool.Pool, u models.User) (string, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	const query = `
		INSERT INTO users (id, username, password_hash, first_name, last_name, email)
		VALUES ($1, $2, $3, $4, $5, $6);
	`
	_, err = tx.Exec(ctx, query, u.ID, u.Username, u.Password, u.FirstName, u.LastName, u.Email)
	if err != nil {
		if isPgError(err, uniqueViolation) {
			return "", ErrUserExists
		}
		return "", err
	}

	chatID, err := joinStudyGroup(ctx, tx, u.ID.String(), u.Group)
	if err != nil {
		return "", err
	}
	return chatID, tx.Commit(ctx)
}

func CheckPassword(ctx context.Context, db *pgxpool.Pool, req *models.LoginRequest) (uuid.UUID, string, error) {
	var userID uuid.UUID
	var username, storedHash string

	const query = `SELECT id, username, password_hash FROM users WHERE email = $1;`
	err := db.QueryRow(ctx, query, req.Email).Scan(&userID, &username, &storedHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return uuid.Nil, "", err
	}

	if bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(req.Password)) != nil {
		return uuid.Nil, "", ErrInvalidCredentials
	}
	return userID, username, nil
}

func GetUsers(ctx context.Context, db *pgxpool.Pool, currentUserID string, searchQuery string) ([]models.UserItem, error) {
	const query = `
		SELECT u.id, u.username, ` + displayName + `, COALESCE(u.avatar_url, '')
		FROM users u
		WHERE u.id != $1 AND u.username ILIKE $2
		ORDER BY u.username ASC
		LIMIT 50;
	`

	rows, err := db.Query(ctx, query, currentUserID, "%"+searchQuery+"%")
	if err != nil {
		return nil, err
	}
	return scanUsers(rows)
}

func GetFriendRequests(ctx context.Context, db *pgxpool.Pool, userID string) ([]models.UserItem, error) {
	const query = `
		SELECT u.id, u.username, ` + displayName + `, COALESCE(u.avatar_url, '')
		FROM users u
		JOIN friends f ON f.user_id = u.id
		WHERE f.friend_id = $1 AND f.status = 'pending'
		ORDER BY f.created_at DESC;
	`

	rows, err := db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	return scanUsers(rows)
}

func RemoveFriend(ctx context.Context, db *pgxpool.Pool, userID, targetID string) error {
	const query = `
		DELETE FROM friends
		WHERE (user_id = $1 AND friend_id = $2)
		   OR (user_id = $2 AND friend_id = $1);
	`

	_, err := db.Exec(ctx, query, userID, targetID)
	return err
}

func GetUserName(ctx context.Context, db *pgxpool.Pool, userID string) (string, error) {
	var name string
	const query = `SELECT ` + displayName + ` FROM users u WHERE u.id = $1;`
	err := db.QueryRow(ctx, query, userID).Scan(&name)
	return name, err
}

func scanUsers(rows pgx.Rows) ([]models.UserItem, error) {
	defer rows.Close()

	users := make([]models.UserItem, 0)
	for rows.Next() {
		var user models.UserItem
		if err := rows.Scan(&user.ID, &user.Username, &user.Name, &user.AvatarURL); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func UserExists(ctx context.Context, db *pgxpool.Pool, userID string) (bool, error) {
	var exists bool
	const query = `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1);`
	err := db.QueryRow(ctx, query, userID).Scan(&exists)
	return exists, err
}

func ChangePassword(ctx context.Context, db *pgxpool.Pool, userID, oldPassword, newPassword string) error {
	var storedHash string
	err := db.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1;`, userID).Scan(&storedHash)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(oldPassword)) != nil {
		return ErrInvalidCredentials
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2;`, string(hash), userID)
	return err
}

func GetProfile(ctx context.Context, db *pgxpool.Pool, currentUserID, targetID string) (*models.UserProfile, error) {
	const query = `
		SELECT u.id, u.username, ` + displayName + `, COALESCE(u.email, ''), u.study_group,
			COALESCE(u.bio, ''), COALESCE(u.avatar_url, ''),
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

	err := db.QueryRow(ctx, query, currentUserID, targetID).Scan(
		&profile.ID, &profile.Username, &profile.Name, &profile.Email, &profile.Group, &profile.Bio, &profile.AvatarURL, &profile.FriendStatus,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	if currentUserID != targetID {
		profile.Email = ""
	}
	return &profile, nil
}

func SendFriendRequest(ctx context.Context, db *pgxpool.Pool, userID, targetID string) (string, bool, error) {
	if userID == targetID {
		return "", false, ErrCannotAddSelf
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback(ctx)

	const checkIncoming = `
		SELECT status FROM friends 
		WHERE user_id = $1 AND friend_id = $2;
	`
	var incomingStatus string
	err = tx.QueryRow(ctx, checkIncoming, targetID, userID).Scan(&incomingStatus)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", false, err
	}

	if incomingStatus == "accepted" {
		return "accepted", false, nil
	}

	if incomingStatus == "pending" {
		const acceptQuery = `
			UPDATE friends SET status = 'accepted' WHERE user_id = $1 AND friend_id = $2;
		`
		if _, err := tx.Exec(ctx, acceptQuery, targetID, userID); err != nil {
			return "", false, err
		}

		const insertBack = `
			INSERT INTO friends (user_id, friend_id, status)
			VALUES ($1, $2, 'accepted')
			ON CONFLICT (user_id, friend_id) DO UPDATE SET status = 'accepted';
		`
		if _, err := tx.Exec(ctx, insertBack, userID, targetID); err != nil {
			return "", false, err
		}

		if err := tx.Commit(ctx); err != nil {
			return "", false, err
		}
		return "accepted", true, nil
	}

	const insertQuery = `
		INSERT INTO friends (user_id, friend_id, status)
		VALUES ($1, $2, 'pending')
		ON CONFLICT (user_id, friend_id) DO NOTHING;
	`
	tag, err := tx.Exec(ctx, insertQuery, userID, targetID)
	if err != nil {
		if isPgError(err, foreignKeyViolation) {
			return "", false, ErrUserNotFound
		}
		return "", false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", false, err
	}

	return "pending_sent", tag.RowsAffected() > 0, nil
}

func GetFriends(ctx context.Context, db *pgxpool.Pool, userID string) ([]models.UserItem, error) {
	const query = `
		SELECT u.id, u.username, ` + displayName + ` AS name, COALESCE(u.avatar_url, '')
		FROM users u
		JOIN friends f ON f.friend_id = u.id
		WHERE f.user_id = $1 AND f.status = 'accepted'
		ORDER BY name ASC;
	`

	rows, err := db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	return scanUsers(rows)
}

func UpdateProfile(ctx context.Context, db *pgxpool.Pool, userID, bio string) (*models.UserProfile, error) {
	_, err := db.Exec(ctx, `UPDATE users SET bio = $1 WHERE id = $2;`, bio, userID)
	if err != nil {
		return nil, err
	}

	return GetProfile(ctx, db, userID, userID)
}

func UpdateAvatar(ctx context.Context, db *pgxpool.Pool, userID, avatarURL string) (string, error) {
	var oldURL string
	err := db.QueryRow(ctx, `SELECT COALESCE(avatar_url, '') FROM users WHERE id = $1;`, userID).Scan(&oldURL)
	if err != nil {
		return "", err
	}

	_, err = db.Exec(ctx, `UPDATE users SET avatar_url = $1 WHERE id = $2;`, avatarURL, userID)
	return oldURL, err
}

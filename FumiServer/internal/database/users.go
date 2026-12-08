package database

import (
	"FumiServer/internal/models"
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Запись нового пользователя в БД
func CreateUser(db *pgxpool.Pool, ctx context.Context, u models.User) error {
	const query = `
		INSERT INTO users (id, username, password_hash)
		VALUES ($1, $2, $3);
	`

	_, err := db.Exec(ctx, query, u.Id, u.Username, u.Password)
	if err != nil {
		log.Printf("Failed to record user: %v", err)
		return err
	}
	return nil
}

// Проверка логина и пароля пользователя
func UserHashPassCompare(ctx context.Context, db *pgxpool.Pool, req *models.AuthJson) (uuid.UUID, error) {
	var userId uuid.UUID
	var storedHash string

	log.Printf("[SERVER AUTH] Attempt login for username: %q", req.Username)

	const query = `SELECT id, password_hash FROM users WHERE username = $1;`
	err := db.QueryRow(ctx, query, req.Username).Scan(&userId, &storedHash)
	if err != nil {
		log.Printf("[SERVER AUTH ERROR] User %q not found in DB: %v", req.Username, err)
		return uuid.Nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(req.Password))
	if err != nil {
		log.Printf("[SERVER AUTH ERROR] Password mismatch for %q: %v", req.Username, err)
		return uuid.Nil, err
	}

	log.Printf("[SERVER AUTH SUCCESS] User %q authenticated successfully!", req.Username)
	return userId, nil
}

// Поиск пользователей для выбора собеседника
func GetUsers(ctx context.Context, db *pgxpool.Pool, currentUserID string, searchQuery string) ([]models.UserItem, error) {
	const query = `
		SELECT id, username
		FROM users
		WHERE id != $1 AND username ILIKE $2
		ORDER BY username ASC
		LIMIT 50;
	`

	rows, err := db.Query(ctx, query, currentUserID, "%"+searchQuery+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]models.UserItem, 0)
	for rows.Next() {
		var id uuid.UUID
		var username string
		if err := rows.Scan(&id, &username); err != nil {
			return nil, err
		}
		users = append(users, models.UserItem{
			ID:       id.String(),
			Username: username,
		})
	}

	return users, rows.Err()
}

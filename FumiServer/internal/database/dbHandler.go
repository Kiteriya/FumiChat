package database

import (
	"FumiServer/internal/logHandler"
	"context"
	"errors"
	"os"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

var DB *pgxpool.Pool

func InitDatabase(ctx context.Context) error {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return errors.New("у файлі .env не вказано DB_URL")
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return err
	}

	DB = pool

	if err := initTables(ctx, DB); err != nil {
		return err
	}
	if err := logHandler.Init(ctx, DB); err != nil {
		return err
	}
	logHandler.Info("Підключено до бази даних", "")
	return nil
}

func initTables(ctx context.Context, db *pgxpool.Pool) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			username VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			bio TEXT DEFAULT '',
			avatar_url VARCHAR(255) DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS friends (
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			friend_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'accepted')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (user_id, friend_id)
		);`,
		`CREATE TABLE IF NOT EXISTS chats (
			id UUID PRIMARY KEY,
			type VARCHAR(20) NOT NULL CHECK (type IN ('direct', 'group')),
			name VARCHAR(255) DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS chat_members (
			chat_id UUID NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (chat_id, user_id)
		);`,
		`CREATE TABLE IF NOT EXISTS messages (
			id UUID PRIMARY KEY,
			chat_id UUID NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
			sender_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			payload TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS logs (
			id BIGSERIAL PRIMARY KEY,
			status VARCHAR(20) NOT NULL CHECK (status IN ('CRITICAL', 'WARNING', 'INFO')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			message TEXT NOT NULL,
			user_id UUID,
			details TEXT NOT NULL DEFAULT ''
		);`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS first_name VARCHAR(50) NOT NULL DEFAULT '';
			ALTER TABLE users ADD COLUMN IF NOT EXISTS last_name VARCHAR(50) NOT NULL DEFAULT '';
			ALTER TABLE users ADD COLUMN IF NOT EXISTS email VARCHAR(255) UNIQUE;
			ALTER TABLE users ADD COLUMN IF NOT EXISTS study_group VARCHAR(30) NOT NULL DEFAULT '';
			ALTER TABLE chats ADD COLUMN IF NOT EXISTS study_group VARCHAR(30) UNIQUE;
			ALTER TABLE logs ADD COLUMN IF NOT EXISTS user_id UUID;
			ALTER TABLE chats ADD COLUMN IF NOT EXISTS direct_key VARCHAR(73);
			ALTER TABLE chat_members ADD COLUMN IF NOT EXISTS role VARCHAR(20) NOT NULL DEFAULT 'member';
			ALTER TABLE chat_members ADD COLUMN IF NOT EXISTS last_read_message_id UUID;
			ALTER TABLE messages ADD COLUMN IF NOT EXISTS client_msg_id VARCHAR(64);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_chats_direct_key ON chats (direct_key);
			CREATE UNIQUE INDEX IF NOT EXISTS idx_messages_client_id
				ON messages (sender_id, client_msg_id) WHERE client_msg_id IS NOT NULL;
			CREATE INDEX IF NOT EXISTS idx_messages_chat ON messages (chat_id, id DESC);
			CREATE INDEX IF NOT EXISTS idx_chat_members_user ON chat_members (user_id);`,
	}

	for _, query := range queries {
		if _, err := tx.Exec(ctx, query); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func isPgError(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

package database

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

// Инициализация пула подключений и создание таблиц
func InitDatabase(ctx context.Context) error {
	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		return errors.New("DB_URL is not set in .env")
	}

	pool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		return err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return err
	}

	DB = pool
	log.Println("Database connected")

	return initTables(ctx, DB)
}

// Создание таблиц и индексов в одной транзакции
func initTables(ctx context.Context, db *pgxpool.Pool) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := []struct {
		name  string
		query string
	}{
		{
			name: "users",
			query: `CREATE TABLE IF NOT EXISTS users (
				id UUID PRIMARY KEY,
				username VARCHAR(255) UNIQUE NOT NULL,
				password_hash VARCHAR(255) NOT NULL,
				bio TEXT DEFAULT '',
				avatar_url VARCHAR(255) DEFAULT '',
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);`,
		},
		{
			name: "friends",
			query: `CREATE TABLE IF NOT EXISTS friends (
				user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				friend_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'accepted')),
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				PRIMARY KEY (user_id, friend_id)
			);`,
		},
		{
			name:  "idx_friends_status",
			query: `CREATE INDEX IF NOT EXISTS idx_friends_status ON friends (user_id, status);`,
		},
		{
			name: "chats",
			query: `CREATE TABLE IF NOT EXISTS chats (
				id UUID PRIMARY KEY,
				type VARCHAR(20) NOT NULL CHECK (type IN ('direct', 'group')),
				name VARCHAR(255),
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);`,
		},
		{
			name: "chat_members",
			query: `CREATE TABLE IF NOT EXISTS chat_members (
				chat_id UUID NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
				user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
				PRIMARY KEY (chat_id, user_id)
			);`,
		},
		{
			name: "messages",
			query: `CREATE TABLE IF NOT EXISTS messages (
				id UUID PRIMARY KEY,
				chat_id UUID NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
				sender_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				payload TEXT NOT NULL,
				created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
			);`,
		},
		{
			name:  "idx_messages_chat_id",
			query: `CREATE INDEX IF NOT EXISTS idx_messages_chat_id ON messages (chat_id, id DESC);`,
		},
	}

	for _, q := range queries {
		if _, err := tx.Exec(ctx, q.query); err != nil {
			log.Printf("Failed to init %s: %v", q.name, err)
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	log.Println("Database tables initialized")
	return nil
}

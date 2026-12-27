package logHandler

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	logFile = "server.log"

	statusCritical = "CRITICAL"
	statusWarning  = "WARNING"
	statusInfo     = "INFO"
)

var db *pgxpool.Pool

func Init(ctx context.Context, pool *pgxpool.Pool) error {
	db = pool
	_, err := db.Exec(ctx, `DELETE FROM logs WHERE created_at < NOW() - INTERVAL '30 days';`)
	return err
}

func Critical(message, userID string, err error) {
	save(statusCritical, message, userID, err)
}

func Warning(message, userID string, err error) {
	save(statusWarning, message, userID, err)
}

func Info(message, userID string) {
	save(statusInfo, message, userID, nil)
}

func save(status, message, userID string, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}

	details := ""
	if err != nil {
		details = err.Error()
	}
	if status == statusCritical {
		saveToFile(message, userID, details)
	}

	if db == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	const query = `INSERT INTO logs (status, message, user_id, details) VALUES ($1, $2, NULLIF($3, '')::uuid, $4);`
	if _, err := db.Exec(ctx, query, status, message, userID, details); err != nil {
		saveToFile("Не вдалося зберегти лог у базу", userID, err.Error())
	}
}

func saveToFile(message, userID, details string) {
	file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer file.Close()

	log.New(file, "", log.LstdFlags).Printf("[%s] %s %s %s", statusCritical, message, userID, details)
}

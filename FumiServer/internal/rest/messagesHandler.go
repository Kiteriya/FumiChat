package rest

import (
	"FumiServer/internal/database"
	"FumiServer/internal/helper"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GetMessagesHandler обрабатывает пагинированный запрос истории сообщений
func GetMessagesHandler(db *pgxpool.Pool, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Авторизация по JWT
	authHeader := r.Header.Get("Authorization")
	tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer"))
	secretKey := os.Getenv("JWT_SECRET")

	ok, currentUserID := helper.ValidateToken(tokenString, []byte(secretKey))
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Валидация target_id
	targetID := strings.TrimSpace(r.URL.Query().Get("target_id"))
	if targetID == "" {
		http.Error(w, "Missing target_id parameter", http.StatusBadRequest)
		return
	}
	if _, err := uuid.Parse(targetID); err != nil {
		http.Error(w, "Invalid target_id UUID format", http.StatusBadRequest)
		return
	}

	// 3. Обработка опционального курсора before
	beforeID := strings.TrimSpace(r.URL.Query().Get("before"))
	if beforeID == "" {
		// Поддержка альтернативного имени параметра before_id для совместимости
		beforeID = strings.TrimSpace(r.URL.Query().Get("before_id"))
	}
	if beforeID != "" {
		if _, err := uuid.Parse(beforeID); err != nil {
			http.Error(w, "Invalid before UUID format", http.StatusBadRequest)
			return
		}
	}

	// 4. Расчет limit (default 50, max 100)
	limit := 50
	if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if limit > 100 {
		limit = 100
	}

	// 5. Поиск или создание личного чата (гарантирует получение chat_id и членство пользователей)
	chatID, err := database.GetOrCreateDirectChat(r.Context(), db, currentUserID, targetID)
	if err != nil {
		if err == database.ErrSameUserChat {
			http.Error(w, "Cannot fetch messages with yourself", http.StatusBadRequest)
			return
		}
		log.Printf("Failed to get direct chat between %s and %s: %v", currentUserID, targetID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 6. Выборка сообщений
	messages, err := database.GetMessagesByCursor(r.Context(), db, chatID, beforeID, limit)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 7. Отправка JSON-ответа
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(messages); err != nil {
		log.Printf("Failed to encode messages response: %v", err)
	}
}

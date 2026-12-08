package rest

import (
	"FumiServer/internal/database"
	"FumiServer/internal/models"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Обработка регистрации нового пользователя
func RegisterHandler(db *pgxpool.Pool, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var u models.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	userId, err := uuid.NewV7()
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	hashPass, err := getHashPassword(u.Password)
	if err != nil {
		log.Printf("Failed to hash password: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	udb := models.User{
		Id:       userId,
		Username: u.Username,
		Password: hashPass,
	}
	if err := database.CreateUser(db, r.Context(), udb); err != nil {
		http.Error(w, "Failed to register user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// Обработка авторизации и выдача JWT-токена
func LoginHandler(db *pgxpool.Pool, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	secretKey := os.Getenv("JWT_SECRET")
	if secretKey == "" {
		log.Println("JWT_SECRET is not set")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	var req models.AuthJson
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	userId, err := database.UserHashPassCompare(r.Context(), db, &req)
	if err != nil || userId == uuid.Nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	claims := jwt.RegisteredClaims{
		Subject:   userId.String(),
		Issuer:    "FumiChat",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signToken, err := token.SignedString([]byte(secretKey))
	if err != nil {
		log.Printf("Failed to sign token: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(models.AuthResponse{JwtTOKEN: signToken}); err != nil {
		log.Printf("Failed to encode login response: %v", err)
	}
}

func getHashPassword(password string) (string, error) {
	hashPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashPass), err
}

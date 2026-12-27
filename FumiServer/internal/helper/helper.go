package helper

import (
	"FumiServer/internal/logHandler"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const MaxBodySize = 3 * 1024 * 1024

var (
	emailPattern = regexp.MustCompile(`^[a-z0-9._-]+@nure\.ua$`)
	groupPattern = regexp.MustCompile(`^[А-ЩЬЮЯІЇЄҐ]{2,12}-\d{2}-\d{1,2}$`)
)

func CreateToken(userID string, secretKey []byte) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    "FumiChat",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secretKey)
}

func AuthenticateRequest(r *http.Request, secretKey []byte) (string, bool) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found {
		return "", false
	}

	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) {
		return secretKey, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || claims.Subject == "" {
		return "", false
	}
	return claims.Subject, true
}

func IsValidEmail(email string) bool {
	return emailPattern.MatchString(email)
}

func HasLength(text string, min, max int) bool {
	n := utf8.RuneCountInString(text)
	return n >= min && n <= max
}

func IsValidGroup(group string) bool {
	return groupPattern.MatchString(strings.ToUpper(group))
}

func IsValidPassword(password string) bool {
	return utf8.RuneCountInString(password) >= 8 && len(password) <= 72
}

func ReadJSON(w http.ResponseWriter, r *http.Request, data any) bool {
	body := http.MaxBytesReader(w, r.Body, MaxBodySize)
	if err := json.NewDecoder(body).Decode(data); err != nil {
		http.Error(w, "Неправильний JSON", http.StatusBadRequest)
		return false
	}
	return true
}

func WriteJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logHandler.Warning("Не вдалося надіслати відповідь", "", err)
	}
}

func InternalError(w http.ResponseWriter) {
	http.Error(w, "Внутрішня помилка сервера", http.StatusInternalServerError)
}

func ServerError(w http.ResponseWriter, message, userID string, err error) {
	logHandler.Warning(message, userID, err)
	InternalError(w)
}

func ParseID(raw string) (string, bool) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	return id.String(), err == nil
}

func ParseIDs(raw []string) ([]string, bool) {
	ids := make([]string, 0, len(raw))
	for _, value := range raw {
		id, ok := ParseID(value)
		if !ok {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

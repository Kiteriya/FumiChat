package helper

import (
	"fmt"
	"log"

	"github.com/golang-jwt/jwt/v5"
)

// Проверка JWT-токена и извлечение ID пользователя
func ValidateToken(tokenString string, secretKey []byte) (bool, string) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secretKey, nil
	})

	if err != nil || token == nil || !token.Valid {
		log.Printf("Token validation failed: %v", err)
		return false, ""
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false, ""
	}

	userId, ok := claims["sub"].(string)
	if !ok {
		return false, ""
	}

	return true, userId
}

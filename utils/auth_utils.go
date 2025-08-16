// handlers/auth_utils.go
package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"messenger/logger"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// Ключ для подписи JWT (в реальном проекте должен браться из конфига)
var jwtKey = []byte("messenger_secret_key")

// Claims — структура для JWT-токена
type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

// ValidateJWT — проверяет и возвращает claims из токена
func ValidateJWT(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}

	return claims, nil
}

// GenerateJWT — генерирует новый JWT-токен для пользователя
func GenerateJWT(userID string) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}

// HashPassword — хэширует пароль
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// CheckPassword — проверяет, совпадает ли пароль с хэшем
func CheckPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateUserID — генерирует уникальный ID для пользователя
func GenerateUserID() string {
	bytes := make([]byte, 8)
	_, err := rand.Read(bytes)

	if err != nil {
		logger.Error("Ошибка генерации UserID", zap.Error(err))
		return hex.EncodeToString([]byte(time.Now().String()))
	}
	return hex.EncodeToString(bytes)
}

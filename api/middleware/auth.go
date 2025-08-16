// api/middleware/auth.go
package middleware

import (
	"context"
	"net/http"
	"strings"

	utils "messenger/utils"
)

// Ключ для контекста
type contextKey string

const UserContextKey contextKey = "userID"

// AuthMiddleware — middleware для проверки JWT
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Получаем заголовок Authorization
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Требуется авторизация", http.StatusUnauthorized)
			return
		}

		// Проверяем формат "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Неверный формат токена", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		// Валидируем токен
		claims, err := utils.ValidateJWT(tokenString) // или другой путь к ValidateJWT
		if err != nil {
			http.Error(w, "Неверный или истёкший токен", http.StatusUnauthorized)
			return
		}

		// Кладём userID в контекст
		ctx := context.WithValue(r.Context(), UserContextKey, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

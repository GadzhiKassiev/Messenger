// api/routes.go
package api

import (
	"encoding/json"
	"messenger/api/handlers"
	"messenger/api/middleware" // Добавляем импорт
	"messenger/config"
	"messenger/services"
	"net/http"
	// Swagger закомментирован, так как не будем его пока использовать
	// httpSwagger "github.com/swaggo/http-swagger"
	// _ "messenger/docs"
)

// RegisterAPIRoutes регистрирует все API маршруты
func RegisterAPIRoutes(mux *http.ServeMux, container *services.Container, cfg *config.Config) {
	// Создаем обработчики
	authHandler := handlers.NewAuthHandler(container.AuthService)
	userHandler := handlers.NewUserHandler(container.UserService)
	messageHandler := handlers.NewMessageHandler(container.MessageService)

	// Базовый путь для API
	const apiBase = "/api/v1"

	// Auth routes (публичные — без AuthMiddleware)
	mux.HandleFunc("POST "+apiBase+"/auth/register", middleware.CORSMiddleware(authHandler.Register))
	mux.HandleFunc("POST "+apiBase+"/auth/login", middleware.CORSMiddleware(authHandler.Login))

	// Защищённые роуты (с AuthMiddleware)
	mux.HandleFunc("POST "+apiBase+"/messages/send", middleware.CORSMiddleware(middleware.AuthMiddleware(messageHandler.SendMessage)))
	mux.HandleFunc("GET "+apiBase+"/users", middleware.CORSMiddleware(middleware.AuthMiddleware(userHandler.GetAllUsers)))
	mux.HandleFunc("GET "+apiBase+"/messages/history", middleware.CORSMiddleware(middleware.AuthMiddleware(messageHandler.GetChatHistory)))

	// Swagger documentation (временно закомментирован)
	// mux.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)

	// Health check с CORS
	mux.HandleFunc("GET /health", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
}

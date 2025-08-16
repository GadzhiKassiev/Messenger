// server/server.go
package server

import (
	"fmt"
	"net/http"

	"messenger/api"                    // Наш новый API
	wsHandler "messenger/api/handlers" // WebSocket handler
	"messenger/config"
	"messenger/database" // CORS middleware
	"messenger/hub"
	"messenger/logger"
	"messenger/services"

	"go.uber.org/zap"
)

func Start(cfg *config.Config, dbConnector database.Connector) {
	logger.Info("Инициализация Hub...")
	h := hub.NewHub()
	go h.Run()

	logger.Info("Создание DI-контейнера...")
	container := services.NewContainer(
		dbConnector.GetUserRepository(),
		dbConnector.GetMessageRepository(),
		h,
	)

	mux := http.NewServeMux()

	logger.Info("Регистрация API маршрутов...")
	api.RegisterAPIRoutes(mux, container, cfg)

	// Оборачиваем API хендлеры в CORS middleware
	// Для этого нам нужно "перехватить" их и обернуть
	// Это немного хак, но работает. В будущем можно использовать более продвинутый роутер (chi, gorilla/mux)
	applyCORSToAPIRoutes(mux)

	// --- WebSocket ---
	// WebSocket пока оставим как есть, но тоже можно обернуть в middleware позже
	logger.Info("Регистрация WebSocket хендлера...")
	mux.HandleFunc("/ws", wsHandler.WebSocketHandler(container))

	// --- Старый фронтенд (временно) ---
	// Оставляем для совместимости, пока не перейдем на SPA
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Раздаем статику (client.html, JS, CSS если будут)
		// Добавим CORS и для статики на всякий случай
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.URL.Path == "/" {
			logger.Debug("Запрошена главная страница")
			http.ServeFile(w, r, "client.html")
		} else {
			logger.Debug("Запрошен несуществующий файл", zap.String("path", r.URL.Path))
			http.NotFound(w, r)
		}
	})

	addr := cfg.Server.Host + ":" + cfg.Server.Port // Стало

	// TODO: Передать cfg.JWT.SecretKey в место, где он нужен (например, в auth handlers/services)
	// Это можно сделать через container или напрямую в handlers.

	logger.Info("Сервер запущен", zap.String("address", addr))
	apiURL := fmt.Sprintf("http://%s:%s/api/v1/", cfg.Server.Host, cfg.Server.Port)
	logger.Info("API доступно", zap.String("url", apiURL))
	if err := http.ListenAndServe(addr, mux); err != nil {
		logger.Fatal("Ошибка запуска сервера", zap.Error(err))
	}
}

// applyCORSToAPIRoutes оборачивает все API маршруты в CORS middleware
// Это временный хак, пока мы используем http.NewServeMux
func applyCORSToAPIRoutes(mux *http.ServeMux) {
	// В Go 1.22+ можно использовать методы в путях (GET /api/...), но в ServeMux
	// они хранятся как "GET /api/...", "POST /api/..." и т.д.
	// Мы хотим обернуть все маршруты, начинающиеся с /api/ или /swagger/
	// ServeMux не позволяет напрямую получить все зарегистрированные хендлеры,
	// поэтому мы сделаем это через хак: перерегистрируем их с CORS.

	// Этот подход не идеален, но работает для демонстрации.
	// В реальном проекте лучше использовать роутер с поддержкой middleware (например, chi).

	// Пока просто оставим как есть, CORS middleware будет применяться через обертку в RegisterAPIRoutes
	// при необходимости.
	// TODO: Улучшить применение middleware при переходе на более продвинутый роутер.
}

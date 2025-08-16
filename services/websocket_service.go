// services/websocket_service.go
package services

import (
	"messenger/hub"
	"messenger/models"
	"messenger/repo"
)

type WebSocketService struct {
	hub            *hub.Hub
	userRepo       repo.UserRepository
	messageRepo    repo.MessageRepository
	messageService *MessageService
}

func NewWebSocketService(h *hub.Hub, userRepo repo.UserRepository, msgRepo repo.MessageRepository, msgService *MessageService) *WebSocketService {
	return &WebSocketService{
		hub:            h,
		userRepo:       userRepo,
		messageRepo:    msgRepo,
		messageService: msgService,
	}
}

// RegisterClient — регистрирует клиента в хабе
func (s *WebSocketService) RegisterClient(client *models.Client) {
	s.hub.Register <- client
}

// UnregisterClient — удаляет клиента из хаба
func (s *WebSocketService) UnregisterClient(client *models.Client) {
	s.hub.Unregister <- client
}

// BroadcastMessage — отправляет сообщение всем
func (s *WebSocketService) BroadcastMessage(data []byte) {
	s.hub.Broadcast <- data
}

// SendToUser — отправляет сообщение конкретному пользователю
func (s *WebSocketService) SendToUser(userID string, data []byte) {
	s.hub.SendTo(userID, data) // предполагаем, что SendTo ищет по UserID
}

// BroadcastToOthers отправляет сообщение всем подключенным клиентам, кроме указанного исключения.
func (s *WebSocketService) BroadcastToOthers(data []byte, excludeUserID string) {
	// Делегируем работу Hub
	s.hub.BroadcastToOthers(data, excludeUserID)
}

// IsUserOnline — проверяет, онлайн ли пользователь
func (s *WebSocketService) IsUserOnline(userID string) bool {
	return s.hub.IsUserOnline(userID)
}

// services/container.go
package services

import (
	"messenger/hub"
	"messenger/repo"
)

// services/container.go
type Container struct {
	UserRepo         repo.UserRepository
	MessageRepo      repo.MessageRepository
	Hub              *hub.Hub
	AuthService      *AuthService
	UserService      *UserService
	MessageService   *MessageService
	WebSocketService *WebSocketService
}

func NewContainer(userRepo repo.UserRepository, msgRepo repo.MessageRepository, h *hub.Hub) *Container {
	authService := NewAuthService(userRepo)
	userService := NewUserService(userRepo)

	webSocketService := &WebSocketService{}
	messageService := &MessageService{}

	webSocketService = NewWebSocketService(h, userRepo, msgRepo, messageService)
	messageService = NewMessageService(msgRepo, userRepo, webSocketService)

	// Обновляем ссылки
	webSocketService.messageService = messageService

	return &Container{
		UserRepo:         userRepo,
		MessageRepo:      msgRepo,
		Hub:              h,
		AuthService:      authService,
		UserService:      userService,
		MessageService:   messageService,
		WebSocketService: webSocketService,
	}
}

func (c *Container) GetHub() *hub.Hub {
	return c.Hub
}

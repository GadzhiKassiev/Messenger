package repo

import (
	"messenger/models"
)

// Интерфейс для работы с сообщениями
type MessageRepository interface {
	SaveMessage(msg *models.Message) error
	GetMessagesForUser(userID string, limit int) ([]models.Message, error)
	GetPendingMessages(userID string) ([]models.Message, error)
	MarkAsDelivered(messageID uint) error
	GetChatHistory(userID1, userID2 string, limit int) ([]models.Message, error)
}

// Интерфейс для работы с пользователями
type UserRepository interface {
	CreateUser(user *models.User) error
	GetUserByName(name string) (*models.User, error)
	GetUserByID(id string) (*models.User, error)
	GetAllUsers() ([]models.User, error)
}

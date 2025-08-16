// services/message_service.go
package services

import (
	"encoding/json"
	"fmt"
	"messenger/api/dto"
	"messenger/logger"
	"messenger/models"
	"messenger/repo"
	"time"

	"go.uber.org/zap"
)

type MessageService struct {
	msgRepo          repo.MessageRepository
	userRepo         repo.UserRepository
	webSocketService *WebSocketService
}

func NewMessageService(msgRepo repo.MessageRepository, userRepo repo.UserRepository, wsService *WebSocketService) *MessageService {
	return &MessageService{
		msgRepo:          msgRepo,
		userRepo:         userRepo,
		webSocketService: wsService,
	}
}

// SendMessage — отправка сообщения (бизнес-логика)
func (s *MessageService) SendMessage(senderID, recipientID, content string) error {
	// Проверки
	if senderID == recipientID {
		return fmt.Errorf("нельзя отправлять сообщение самому себе")
	}

	// Проверяем, существует ли получатель
	_, err := s.userRepo.GetUserByID(recipientID)
	if err != nil {
		return fmt.Errorf("получатель не найден")
	}

	// Создаём сообщение
	msg := &models.Message{
		SenderID:    senderID,
		RecipientID: recipientID,
		Content:     content,
		Timestamp:   time.Now(),
		Delivered:   false, // По умолчанию не доставлено
	}

	// Сохраняем в БД
	if err := s.msgRepo.SaveMessage(msg); err != nil {
		return fmt.Errorf("ошибка сохранения: %w", err)
	}

	// Подготавливаем сообщение для отправки через WebSocket
	msg.Sender = s.getUserName(senderID) // Получаем имя отправителя для отображения
	data, err := json.Marshal(msg)
	if err != nil {
		logger.Error("Ошибка маршалинга сообщения для WebSocket", zap.Error(err))
		// Не возвращаем ошибку, так как сообщение уже сохранено
		return nil
	}

	// Проверяем, онлайн ли получатель
	if s.webSocketService.IsUserOnline(recipientID) {
		// Отправляем получателю через WebSocket
		s.webSocketService.SendToUser(recipientID, data)
		// Помечаем как доставленное
		_ = s.msgRepo.MarkAsDelivered(msg.ID)
		msg.Delivered = true
	} else {
		logger.Info("Пользователь оффлайн, сообщение сохранено как ожидающее доставки", zap.String("recipientID", recipientID))
	}

	return nil
}

// GetChatHistory — получение истории сообщений между двумя пользователями
func (s *MessageService) GetChatHistory(currentUserID, otherUserID string, limit int) ([]dto.MessageResponse, error) {
	// Получаем сообщения из БД
	messages, err := s.msgRepo.GetChatHistory(currentUserID, otherUserID, limit)
	if err != nil {
		logger.Error("❌ Ошибка GetChatHistory", zap.Error(err))
		return nil, err
	}

	// Преобразуем в DTO
	var result []dto.MessageResponse
	for _, msg := range messages {
		result = append(result, dto.MessageResponse{
			ID:          msg.ID,
			SenderID:    msg.SenderID,
			RecipientID: msg.RecipientID,
			Content:     msg.Content,
			Timestamp:   msg.Timestamp,
		})
	}

	return result, nil
}

// GetPendingMessages — получение недоставленных сообщений
func (s *MessageService) GetPendingMessages(userID string) ([]models.Message, error) {
	return s.msgRepo.GetPendingMessages(userID)
}

// MarkAsDelivered — пометить сообщение как доставленное
func (s *MessageService) MarkAsDelivered(messageID uint) error {
	return s.msgRepo.MarkAsDelivered(messageID)
}

// Вспомогательный метод для получения имени пользователя
func (s *MessageService) getUserName(userID string) string {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return "Неизвестный"
	}
	return user.Name
}

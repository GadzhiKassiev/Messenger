// api/dto/message_dto.go
package dto

import "time"

// SendMessageRequest — запрос на отправку сообщения
type SendMessageRequest struct {
	RecipientID string `json:"recipient_id" validate:"required"`
	Content     string `json:"content" validate:"required,min=1"`
}

// MessageResponse — ответ с сообщением
type MessageResponse struct {
	ID          uint      `json:"id"`
	SenderID    string    `json:"sender_id"`
	Sender      string    `json:"sender"` // имя отправителя
	RecipientID string    `json:"recipient_id"`
	Recipient   string    `json:"recipient"` // имя получателя
	Content     string    `json:"content"`
	Timestamp   time.Time `json:"timestamp"` // ISO формат
}

package models

import "time"

type Message struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	SenderID    string    `gorm:"not null" json:"sender_id"`
	RecipientID string    `gorm:"not null" json:"recipient_id"`
	Content     string    `gorm:"not null" json:"content"`
	Timestamp   time.Time `gorm:"autoCreateTime" json:"timestamp"`
	IsGroup     bool      `gorm:"default:false" json:"is_group"`
	Delivered   bool      `gorm:"default:false" json:"delivered"`

	// Для совместимости с WebSocket
	Sender    string `json:"sender" gorm:"-"`    // игнорируется GORM
	Recipient string `json:"recipient" gorm:"-"` // игнорируется GORM
}

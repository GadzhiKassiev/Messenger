package sqlite

import (
	"messenger/models"
	"messenger/repo"

	"gorm.io/gorm"
)

type SQLiteMessageRepo struct {
	DB *gorm.DB
}

func NewSQLiteMessageRepo(db *gorm.DB) repo.MessageRepository {
	return &SQLiteMessageRepo{DB: db}
}

func (r *SQLiteMessageRepo) SaveMessage(msg *models.Message) error {
	return r.DB.Create(msg).Error
}

func (r *SQLiteMessageRepo) GetMessagesForUser(userID string, limit int) ([]models.Message, error) {
	var messages []models.Message
	err := r.DB.
		Where("sender_id = ? OR recipient_id = ?", userID, userID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

func (r *SQLiteMessageRepo) GetPendingMessages(userID string) ([]models.Message, error) {
	var messages []models.Message
	err := r.DB.
		Where("recipient_id = ? AND delivered = false", userID).
		Find(&messages).Error
	return messages, err
}

func (r *SQLiteMessageRepo) MarkAsDelivered(messageID uint) error {
	return r.DB.Model(&models.Message{}).Where("id = ?", messageID).Update("delivered", true).Error
}

func (r *SQLiteMessageRepo) GetChatHistory(userID1, userID2 string, limit int) ([]models.Message, error) {
	var messages []models.Message
	err := r.DB.
		Where("(sender_id = ? AND recipient_id = ?) OR (sender_id = ? AND recipient_id = ?)", userID1, userID2, userID2, userID1).
		Order("timestamp ASC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

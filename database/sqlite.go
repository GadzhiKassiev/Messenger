// Package database - реализация для SQLite
package database

import (
	"fmt"
	"messenger/models"
	"messenger/repo"
	sqliteRepo "messenger/repository/sqlite"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type SQLiteConnector struct {
	dbPath   string
	db       *gorm.DB
	msgRepo  repo.MessageRepository
	userRepo repo.UserRepository
}

func NewSQLiteConnector(dbPath string) Connector {
	return &SQLiteConnector{
		dbPath: dbPath,
	}
}

func (c *SQLiteConnector) Connect() error {
	var err error
	c.db, err = gorm.Open(sqlite.Open(c.dbPath), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("не удалось подключиться к SQLite: %w", err)
	}

	// Выполняем миграции
	if err = c.db.AutoMigrate(&models.User{}, &models.Message{}); err != nil {
		return fmt.Errorf("ошибка миграции SQLite: %w", err)
	}

	// Инициализируем репозитории
	c.msgRepo = sqliteRepo.NewSQLiteMessageRepo(c.db)
	c.userRepo = sqliteRepo.NewSQLiteUserRepo(c.db)

	return nil
}

func (c *SQLiteConnector) Close() error {
	if c.db != nil {
		sqlDB, err := c.db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

func (c *SQLiteConnector) GetMessageRepository() repo.MessageRepository {
	return c.msgRepo
}

func (c *SQLiteConnector) GetUserRepository() repo.UserRepository {
	return c.userRepo
}

func (c *SQLiteConnector) GetType() string {
	return "sqlite"
}

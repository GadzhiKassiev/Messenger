// Package database предоставляет интерфейсы для подключения к БД
package database

import (
	"messenger/config"
	"messenger/repo"
)

// Connector - интерфейс для подключения к БД
type Connector interface {
	Connect() error
	Close() error
	GetMessageRepository() repo.MessageRepository
	GetUserRepository() repo.UserRepository
	GetType() string
}

// Factory - фабрика для создания коннекторов
type Factory struct{}

func NewFactory() *Factory {
	return &Factory{}
}

func (f *Factory) CreateConnector(cfg *config.Config) (Connector, error) {
	switch cfg.DBType {
	case "sqlite":
		return NewSQLiteConnector(cfg.SQLitePath), nil
	case "mongodb":
		return NewMongoDBConnector(cfg.MongoURI), nil
	default:
		return nil, &UnsupportedDBError{DBType: cfg.DBType}
	}
}

// UnsupportedDBError - ошибка для неподдерживаемой БД
type UnsupportedDBError struct {
	DBType string
}

func (e *UnsupportedDBError) Error() string {
	return "Неподдерживаемый тип БД: " + e.DBType
}

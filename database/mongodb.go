// Package database - реализация для MongoDB
package database

import (
	"context"
	"fmt"
	"messenger/repo"
	mongodbRepo "messenger/repository/mongodb"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBConnector struct {
	uri      string
	client   *mongo.Client
	msgRepo  repo.MessageRepository
	userRepo repo.UserRepository
}

func NewMongoDBConnector(uri string) Connector {
	return &MongoDBConnector{
		uri: uri,
	}
}

func (c *MongoDBConnector) Connect() error {
	clientOptions := options.Client().ApplyURI(c.uri)
	var err error
	c.client, err = mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к MongoDB: %w", err)
	}

	// Проверка подключения
	if err = c.client.Ping(context.TODO(), nil); err != nil {
		return fmt.Errorf("не удалось выполнить Ping к MongoDB: %w", err)
	}

	// Инициализируем репозитории
	db := c.client.Database("messenger")
	c.msgRepo = mongodbRepo.NewMongoDBMessageRepo(db.Collection("messages"))
	c.userRepo = mongodbRepo.NewMongoDBUserRepo(db.Collection("users"))

	return nil
}

func (c *MongoDBConnector) Close() error {
	if c.client != nil {
		return c.client.Disconnect(context.TODO())
	}
	return nil
}

func (c *MongoDBConnector) GetMessageRepository() repo.MessageRepository {
	return c.msgRepo
}

func (c *MongoDBConnector) GetUserRepository() repo.UserRepository {
	return c.userRepo
}

func (c *MongoDBConnector) GetType() string {
	return "mongodb"
}

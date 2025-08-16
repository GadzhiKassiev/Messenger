package models

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	ID     string
	Name   string
	UserID string // Добавляем для аутентификации
	Conn   *websocket.Conn
	Send   chan []byte
}

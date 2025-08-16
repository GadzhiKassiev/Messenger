// api/handlers/websocket.go
package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"messenger/logger"
	"messenger/models"
	"messenger/services"
	handlers "messenger/utils"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Для разработки разрешаем все origins
	},
}

// WebSocketHandler создает обработчик WebSocket подключения.
// Он использует services.Container для доступа к бизнес-логике и хабу.
func WebSocketHandler(container *services.Container) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// --- Аутентификация ---
		tokenString := r.URL.Query().Get("token")
		if tokenString == "" {
			http.Error(w, "Требуется токен", http.StatusUnauthorized)
			return
		}

		claims, err := handlers.ValidateJWT(tokenString)
		if err != nil {
			http.Error(w, "Неверный токен", http.StatusUnauthorized)
			return
		}

		user, err := container.UserRepo.GetUserByID(claims.UserID)
		if err != nil {
			http.Error(w, "Пользователь не найден", http.StatusUnauthorized)
			return
		}

		// --- Апгрейд соединения ---
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			logger.Fatal("Ошибка апгрейда до WebSocket", zap.Error(err))
			return
		}

		// --- Создание и регистрация клиента ---
		client := &models.Client{
			ID:     handlers.GenerateUserID(), // Внутренний ID для хаба
			Name:   user.Name,
			UserID: user.ID, // ID пользователя из БД - ключевой момент для маршрутизации
			Conn:   conn,
			Send:   make(chan []byte, 256),
		}

		// Регистрируем клиента через сервисный слой
		container.WebSocketService.RegisterClient(client)

		// --- Отправляем недоставленные сообщения ---
		go func() {
			// Небольшая задержка, чтобы клиент успел зарегистрироваться в хабе
			time.Sleep(1 * time.Second)

			pendingMessages, err := container.MessageService.GetPendingMessages(client.UserID)
			if err != nil {
				logger.Fatal("Ошибка получения недоставленных сообщений", zap.String("userID", client.UserID), zap.Error(err))
				return
			}

			logger.Info("количесвто недоставленых сообщений", zap.Int("amount", len(pendingMessages)), zap.String("userID", client.UserID))

			for _, msg := range pendingMessages {
				// Подготавливаем сообщение для отправки
				// Получаем имя отправителя
				if senderUser, err := container.UserRepo.GetUserByID(msg.SenderID); err == nil {
					msg.Sender = senderUser.Name
				} else {
					msg.Sender = "Неизвестный"
				}

				data, err := json.Marshal(msg)
				if err != nil {
					logger.Fatal("Ошибка маршалинга недоставленного сообщения", zap.Error(err))
					continue
				}

				// Отправляем клиенту
				select {
				case client.Send <- data:
					logger.Info("Недоставленное сообщение отправлено", zap.Uint("id", msg.ID), zap.String("userID", client.UserID))
					// Помечаем как доставленное
					if markErr := container.MessageService.MarkAsDelivered(msg.ID); markErr != nil {
						logger.Error("Недоставленное сообщение отправлено", zap.Uint("id", msg.ID), zap.Error(markErr))
					}
				default:
					logger.Info("Канал клиента переполнен, не удалось отправить сообщение", zap.String("userID", client.UserID), zap.Uint("id", msg.ID))
				}
			}
		}()

		// --- Запуск обработчиков сообщений ---
		go clientWrite(client, container)
		go clientRead(client, container)
	}
}

// clientWrite отвечает за отправку сообщений клиенту.
func clientWrite(client *models.Client, container *services.Container) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		// Используем сервис для unregister
		container.WebSocketService.UnregisterClient(client)
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			if !ok {
				// Канал закрыт, отправляем сообщение о закрытии
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				// Ошибка создания writer, выходим
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				// Ошибка закрытия writer, выходим
				return
			}

		case <-ticker.C:
			// Отправляем ping-сообщение для проверки активности
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				// Ошибка отправки ping, выходим
				return
			}
		}
	}
}

// clientRead отвечает за прием сообщений от клиента.
func clientRead(client *models.Client, container *services.Container) {
	// Устанавливаем обработчик pong (отвечает на пинги сервера)
	client.Conn.SetPongHandler(func(string) error {
		logger.Info("pong от клиента (ID)", zap.String("name", client.Name), zap.String("userID", client.UserID))
		return nil
	})

	defer func() {
		// Используем сервис для unregister
		container.WebSocketService.UnregisterClient(client)
		client.Conn.Close()
	}()

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("Неожиданная ошибка чтения WebSocket от клиента", zap.String("name", client.Name), zap.String("userID", client.UserID), zap.Error(err))
			} else {
				logger.Error("Клиент (ID) закрыл соединение", zap.String("name", client.Name), zap.String("userID", client.UserID), zap.Error(err))
			}
			break
		}

		// --- Обработка входящего сообщения ---
		var msg models.Message
		if err := json.Unmarshal(message, &msg); err != nil {
			logger.Error("Ошибка парсинга JSON от клиента (ID)", zap.String("name", client.Name), zap.String("userID", client.UserID), zap.Error(err))
			// Можно отправить клиенту сообщение об ошибке
			continue
		}

		// --- Защита и обогащение данных ---
		// Добавляем timestamp если его нет
		if msg.Timestamp.IsZero() {
			msg.Timestamp = time.Now()
		}
		// Добавляем отправителя (защита от подделки)
		msg.Sender = client.Name
		// Добавляем ID отправителя (защита от подделки)
		msg.SenderID = client.UserID

		// --- Бизнес-логика: сохранение сообщения ---
		// Вместо прямого вызова репозитория, используем сервис
		if err := container.MessageService.SendMessage(msg.SenderID, msg.RecipientID, msg.Content); err != nil {
			logger.Error("Ошибка сохранения сообщения от клиента (ID)", zap.String("name", client.Name), zap.String("userID", client.UserID), zap.Error(err))
			// Можно отправить клиенту сообщение об ошибке
			continue
		}

		// --- Подготовка к отправке ---
		// Преобразуем обратно в JSON для отправки получателю
		data, err := json.Marshal(msg)
		if err != nil {
			logger.Error("Ошибка маршалинга сообщения для рассылки клиенту (ID)", zap.String("name", client.Name), zap.String("userID", client.UserID), zap.Error(err))
			continue
		}

		// --- Отправка сообщения ---
		// Используем сервис для отправки
		if msg.RecipientID != "" {
			// Личное сообщение
			container.WebSocketService.SendToUser(msg.RecipientID, data)
		} else {
			// Широковещательное сообщение (если нужно)
			container.WebSocketService.BroadcastToOthers(data, msg.SenderID)
		}
	}
}

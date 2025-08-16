package hub

import (
	"messenger/logger"
	"messenger/models"
	"sync"

	"go.uber.org/zap"
)

type Hub struct {
	mu sync.Mutex // <-- Добавляем Mutex
	// mu         sync.RWMutex // sync.Mutex тоже подходит, RWMutex если часто читаем
	Clients    map[*models.Client]bool
	Broadcast  chan []byte
	Register   chan *models.Client
	Unregister chan *models.Client
	// Новый канал для широковещательной рассылки с исключением
	BroadcastToOthersChan chan BroadcastToOthersMsg // <-- Новый канал
}

type BroadcastToOthersMsg struct {
	Message       []byte
	ExcludeUserID string
}

func NewHub() *Hub {
	return &Hub{
		// mu: sync.Mutex{}, // Нольвое значение sync.Mutex готово к использованию
		Broadcast:             make(chan []byte),
		Register:              make(chan *models.Client),
		Unregister:            make(chan *models.Client),
		Clients:               make(map[*models.Client]bool),
		BroadcastToOthersChan: make(chan BroadcastToOthersMsg), // <-- Инициализируем
		mu:                    sync.Mutex{},
	}
}

// Обновляем Run
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client] = true
			h.mu.Unlock()
			logger.Info("Клиент (ID) зарегистрирован", zap.String("name", client.Name), zap.String("userID", client.UserID))

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				// Предполагается, что client.Send уже закрыт вызывающим кодом (например, в clientWrite)
				// close(client.Send) // Обычно закрывается в clientWrite или clientRead при defer
				logger.Info("Клиент (ID) отключен", zap.String("name", client.Name), zap.String("userID", client.UserID))
			}
			h.mu.Unlock()

		// case message := <-h.Broadcast: // <-- ЗАКОММЕНТИРОВАН СТАРЫЙ BROADCAST
		// 	h.mu.Lock()
		// 	// Отправляем ВСЕМ
		// 	log.Printf("📢 Hub.Run: Broadcast получено")
		// 	for client := range h.Clients {
		// 		select {
		// 		case client.Send <- message:
		// 			log.Printf("  ✉️ Сообщение отправлено клиенту %s (ID: %s)", client.Name, client.UserID)
		// 		default:
		// 			// Закрываем соединение, если канал переполнен
		// 			log.Printf("  ⚠️ Канал клиента %s (ID: %s) переполнен", client.Name, client.UserID)
		// 			close(client.Send)
		// 			delete(h.Clients, client)
		// 		}
		// 	}
		// 	h.mu.Unlock()
		// Новый case для BroadcastToOthers
		case broadcastMsg := <-h.BroadcastToOthersChan:
			h.mu.Lock()
			logger.Info("📢 Hub.Run: BroadcastToOthers получено для UserID", zap.String("userID", broadcastMsg.ExcludeUserID))
			for client := range h.Clients {
				// Отправляем всем, кроме клиента с excludeUserID
				if client.UserID != broadcastMsg.ExcludeUserID {
					// Используем неблокирующий send
					select {
					case client.Send <- broadcastMsg.Message:
						logger.Info("✉️ Сообщение отправлено клиенту (ID)", zap.String("name", client.Name), zap.String("userID", client.UserID))
					default:
						logger.Info("⚠️ Канал клиента (ID) переполнен, закрываем", zap.String("name", client.Name), zap.String("userID", client.UserID))
						// Важно: закрытие канала должно быть согласовано с тем, где он читается.
						// Обычно close(client.Send) вызывается в месте, где соединение завершается окончательно.
						// Например, в defer в clientRead или clientWrite.
						// Здесь мы просто сигнализируем, что соединение "мертвое" и удаляем клиента.
						// Hub.Run должен обработать закрытие канала или удаление клиента.
						// В оригинальном коде это делалось через Unregister или проверку в select.
						// Чтобы не усложнять, просто закроем канал здесь. Удаление пусть сделает Unregister
						// или Hub.Run при следующей итерации, если обнаружит закрытый канал.
						// Более надежный способ - отправить в h.Unregister.
						// h.Unregister <- client // Это потокобезопасно, так как h.Unregister - канал.
						// Но тогда нужно быть уверенным, что clientRead/clientWrite не попытаются
						// записать в client.Send после закрытия.
						// Для простоты сейчас просто закроем канал. Удаление - позже или через Unregister.
						close(client.Send) // Это сигнализирует clientWrite/clientRead о закрытии
						// delete(h.Clients, client) // НЕЛЬЗЯ делать во время range по h.Clients!
						// Лучше отправить в канал h.Unregister. Это потокобезопасно.
						// Но отправка в тот же канал изнутри select, который его читает, может быть опасной.
						// Лучше всего: не удалять здесь, пусть Hub.Run обработает закрытый канал или Unregister.
						// Но оригинальный код не проверяет закрытие канала в select напрямую.
						// Проще отправить в Unregister.
						// Однако, отправка в h.Unregister изнутри select по h.BroadcastToOthersChan
						// может привести к блокировке, если буфер канала Unregister полон.
						// Лучший способ - это действительно отправить в Unregister.
						// h.Unregister <- client // Потокобезопасно через канал.
						// Но для минимизации изменений в логике Hub.Run, оставим как есть.
						// Закрываем канал, клиент сам "умрет" и попадет в Unregister или будет удален позже.
						// Или удалим напрямую, но с осторожностью.
						// Безопаснее: отправить в h.Unregister.
						h.Unregister <- client // Да, это правильный способ уведомить Hub о необходимости удаления.
					}
				} else {
					logger.Info("🚫 Пропускаем клиента (ID) - это отправитель", zap.String("name", client.Name), zap.String("userID", client.UserID))
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) SendTo(userID string, message []byte) {
	for client := range h.Clients {
		if client.UserID == userID {
			select {
			case client.Send <- message:
				logger.Info("✉️ Сообщение отправлено клиенту", zap.String("name", client.Name))
			default:
				logger.Info("⚠️ Канал клиента переполнен", zap.String("name", client.Name))
				close(client.Send)
				delete(h.Clients, client)
			}
			return
		}
	}
	logger.Info("Получатель не найден", zap.String("userID", userID))
}

// IsUserOnline проверяет, есть ли подключённый клиент с таким UserID
func (h *Hub) IsUserOnline(userID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.Clients {
		if client.UserID == userID {
			return true
		}
	}
	return false
}

// // (Опционально) Закомментируем или удалим старый метод Broadcast, если он больше нигде не используется.
// // Broadcast отправляет сообщение всем клиентам.
// // func (h *Hub) Broadcast(message []byte) {
// // 	// Отправляем в канал, обработкой займется Hub.Run
// // 	h.Broadcast <- message
// // }

// Добавляем метод BroadcastToOthers
// BroadcastToOthers отправляет сообщение всем клиентам, кроме клиента с указанным userID.
func (h *Hub) BroadcastToOthers(message []byte, excludeUserID string) {
	// Отправляем в канал, обработкой займется Hub.Run
	h.BroadcastToOthersChan <- BroadcastToOthersMsg{
		Message:       message,
		ExcludeUserID: excludeUserID,
	}
}

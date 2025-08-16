package hub

import (
	"bytes"
	"log"
	"messenger/models"
	"os"
	"strings"
	"testing"
	"time"
)

// func TestHub_RegisterClient(t *testing.T) {
// 	hub := NewHub()
// 	client := &models.Client{
// 		ID:   "test123",
// 		Name: "Тестовый клиент",
// 		Send: make(chan []byte, 1),
// 	}

// 	// Регистрируем клиента
// 	hub.Register <- client

// 	// Запускаем hub в отдельной горутине
// 	go hub.Run()

// 	// Ждём немного, чтобы hub обработал сообщение
// 	// В реальных тестах лучше использовать sync.WaitGroup или каналы
// 	// Но для простоты — time.Sleep
// 	time.Sleep(10 * time.Millisecond)

// 	if len(hub.Clients) != 1 {
// 		t.Errorf("Ожидался 1 клиент, получено: %d", len(hub.Clients))
// 	}

// 	if !hub.Clients[client] {
// 		t.Error("Клиент не был зарегистрирован")
// 	}
// }

func TestHub_RegisterClient(t *testing.T) {
	h := NewHub()
	client := &models.Client{
		ID:   "test123",
		Name: "Тестовый клиент",
		Send: make(chan []byte, 1),
	}

	// Канал для уведомления о завершении
	done := make(chan bool)

	go func() {
		h.Run()
		done <- true
	}()

	// Отправляем клиента на регистрацию
	h.Register <- client

	// Ждём немного, чтобы hub обработал
	time.Sleep(10 * time.Millisecond)

	// Проверяем
	if len(h.Clients) != 1 {
		t.Errorf("Ожидался 1 клиент, получено: %d", len(h.Clients))
	}

	if !h.Clients[client] {
		t.Error("Клиент не был зарегистрирован")
	}

	// Останавливаем hub (необязательно в тесте, но для чистоты)
	// Мы не можем остановить Run(), так как он бесконечный
	// Поэтому просто завершаем тест
}

func TestHub_UnregisterClient(t *testing.T) {
	hub := NewHub()
	client := &models.Client{
		ID:   "test123",
		Name: "Тестовый клиент",
		Send: make(chan []byte, 1),
	}

	hub.Clients[client] = true

	go hub.Run()

	hub.Unregister <- client
	time.Sleep(10 * time.Millisecond)

	if len(hub.Clients) != 0 {
		t.Errorf("Ожидалось 0 клиентов, получено: %d", len(hub.Clients))
	}
}

func TestHub_SendTo(t *testing.T) {
	hub := NewHub()
	client := &models.Client{
		ID:   "target123",
		Name: "Целевой клиент",
		Send: make(chan []byte, 1),
	}

	hub.Clients[client] = true

	message := []byte("Привет, личное сообщение!")
	hub.SendTo("target123", message)

	select {
	case msg := <-client.Send:
		if string(msg) != string(message) {
			t.Errorf("Ожидалось сообщение '%s', получено '%s'", message, msg)
		}
	default:
		t.Error("Сообщение не было отправлено клиенту")
	}
}

func TestHub_SendTo_NonExistentClient(t *testing.T) {
	hub := NewHub()
	// Не добавляем клиентов

	// Перенаправляем логи, чтобы проверить сообщение
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	message := []byte("Сообщение в никуда")
	hub.SendTo("nonexistent", message)

	time.Sleep(10 * time.Millisecond)

	if !strings.Contains(buf.String(), "Получатель с ID nonexistent не найден") {
		t.Error("Ожидалось сообщение об отсутствии клиента")
	}
}

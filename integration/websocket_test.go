package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	wsHandlers "messenger/api/handlers"
	"messenger/hub"
	"messenger/models"
	"messenger/services"

	"github.com/gorilla/websocket"
)

// MockUserRepository - мock реализация UserRepository
type MockUserRepository struct {
	User *models.User
	Err  error
}

func (m *MockUserRepository) CreateUser(user *models.User) error {
	return m.Err
}
func (m *MockUserRepository) GetUserByName(name string) (*models.User, error) {
	return m.User, m.Err
}
func (m *MockUserRepository) GetUserByID(id string) (*models.User, error) {
	return m.User, m.Err
}
func (m *MockUserRepository) GetAllUsers() ([]models.User, error) {
	if m.User != nil {
		return []models.User{*m.User}, m.Err
	}
	return []models.User{}, m.Err
}

// MockMessageRepository - мock реализация MessageRepository
type MockMessageRepository struct {
	Err error
}

func (m *MockMessageRepository) SaveMessage(msg *models.Message) error {
	return m.Err
}
func (m *MockMessageRepository) GetMessagesForUser(userID string, limit int) ([]models.Message, error) {
	return []models.Message{}, m.Err
}
func (m *MockMessageRepository) GetPendingMessages(userID string) ([]models.Message, error) {
	return []models.Message{}, m.Err
}
func (m *MockMessageRepository) MarkAsDelivered(messageID uint) error {
	return m.Err
}
func (m *MockMessageRepository) GetChatHistory(userID1, userID2 string, limit int) ([]models.Message, error) {
	return []models.Message{}, m.Err
}

func TestWebSocketConnection(t *testing.T) {
	h := hub.NewHub()
	go h.Run()

	// Создаем моки репозиториев
	userRepo := &MockUserRepository{
		User: &models.User{
			ID:       "test-user-id",
			Name:     "ТестовыйПользователь",
			Password: "", // В тесте пароль не проверяется
		},
		Err: nil,
	}
	msgRepo := &MockMessageRepository{Err: nil}

	// Создаем DI-контейнер
	container := services.NewContainer(userRepo, msgRepo, h)

	// Передаем контейнер в обработчик
	handler := wsHandlers.WebSocketHandler(container)
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")
	ws, _, err := websocket.DefaultDialer.Dial(url+"?token=Тест", nil)
	if err != nil {
		t.Fatalf("Не удалось подключиться: %v", err)
	}
	defer ws.Close()

	// Отправляем сообщение
	msg := models.Message{
		Sender:    "Тест",
		Content:   "Привет из теста!",
		Timestamp: time.Now(),
	}

	data, _ := json.Marshal(msg)
	err = ws.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		t.Fatalf("Ошибка отправки: %v", err)
	}

	// Читаем ответ (если broadcast включен)
	done := make(chan bool)
	go func() {
		_, received, err := ws.ReadMessage()
		if err != nil {
			t.Errorf("Ошибка чтения: %v", err)
		} else {
			t.Logf("Получено: %s", received)
		}
		done <- true
	}()

	select {
	case <-done:
		// Успех
	case <-time.After(2 * time.Second):
		t.Fatal("Таймаут ожидания сообщения")
	}
}

// api/handlers/messages.go
package handlers

import (
	"encoding/json"
	"messenger/api/dto"
	"messenger/api/middleware"
	"messenger/services"
	"net/http"
)

type MessageHandler struct {
	messageService *services.MessageService
}

func NewMessageHandler(messageService *services.MessageService) *MessageHandler {
	return &MessageHandler{messageService: messageService}
}

// SendMessage godoc
// @Summary Отправить сообщение
// @Description Отправляет личное сообщение другому пользователю
// @Tags messages
// @Accept  json
// @Produce  json
// @Param request body dto.SendMessageRequest true "Сообщение"
// @Success 200 {object} map[string]string "Сообщение отправлено"
// @Failure 400 {object} map[string]string "Ошибка валидации"
// @Failure 401 {object} map[string]string "Не авторизован"
// @Failure 500 {object} map[string]string "Внутренняя ошибка"
// @Router /api/v1/messages/send [post]
// @Security Bearer
func (h *MessageHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	// Получаем userID из контекста
	userID, ok := r.Context().Value(middleware.UserContextKey).(string)
	if !ok {
		http.Error(w, "Не удалось получить пользователя", http.StatusInternalServerError)
		return
	}

	var req dto.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	// Простая валидация
	if req.RecipientID == "" || req.Content == "" {
		http.Error(w, "Получатель и текст обязательны", http.StatusBadRequest)
		return
	}

	// Отправляем через сервис
	if err := h.messageService.SendMessage(userID, req.RecipientID, req.Content); err != nil {
		http.Error(w, "Ошибка отправки сообщения", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Сообщение отправлено"})
}

func (h *MessageHandler) GetChatHistory(w http.ResponseWriter, r *http.Request) {
	// Получаем userID из контекста
	userID, ok := r.Context().Value(middleware.UserContextKey).(string)
	if !ok {
		http.Error(w, "Не удалось получить пользователя", http.StatusInternalServerError)
		return
	}

	// Получаем ID собеседника из query параметра
	otherUserID := r.URL.Query().Get("with")
	if otherUserID == "" {
		http.Error(w, "Параметр 'with' обязателен", http.StatusBadRequest)
		return
	}

	// Получаем историю через сервис
	history, err := h.messageService.GetChatHistory(userID, otherUserID, 50)
	if err != nil {
		http.Error(w, "Ошибка загрузки истории", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

// api/handlers/users.go
package handlers

import (
	"encoding/json"
	"net/http"

	"messenger/services"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// GetAllUsers godoc
// @Summary Получить список всех пользователей
// @Description Возвращает список всех зарегистрированных пользователей (только ID и имя)
// @Tags users
// @Produce  json
// @Success 200 {array} dto.UserResponse
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/users [get]
// @Security Bearer
func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetAllUsers()
	if err != nil {
		http.Error(w, "Ошибка получения списка пользователей", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

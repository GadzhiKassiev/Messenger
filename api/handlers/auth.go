// api/handlers/auth.go
package handlers

import (
	"encoding/json"
	"net/http"

	"messenger/api/dto"
	"messenger/services"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register godoc
// @Summary Регистрация нового пользователя
// @Description Регистрирует нового пользователя в системе
// @Tags auth
// @Accept  json
// @Produce  json
// @Param request body dto.RegisterRequest true "Данные для регистрации"
// @Success 201 {object} map[string]string "Пользователь создан"
// @Failure 400 {object} map[string]string "Ошибка валидации"
// @Failure 409 {object} map[string]string "Пользователь уже существует"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	// Простая валидация (в будущем можно использовать библиотеку валидации)
	if req.Name == "" || len(req.Password) < 6 {
		http.Error(w, "Имя не может быть пустым, пароль должен быть не менее 6 символов", http.StatusBadRequest)
		return
	}

	if err := h.authService.Register(req); err != nil {
		// Проверяем тип ошибки
		switch err.(type) {
		case *services.UserAlreadyExistsError:
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			http.Error(w, "Ошибка регистрации", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Пользователь успешно зарегистрирован"})
}

// Login godoc
// @Summary Вход пользователя
// @Description Аутентифицирует пользователя и возвращает JWT токен
// @Tags auth
// @Accept  json
// @Produce  json
// @Param request body dto.LoginRequest true "Учетные данные"
// @Success 200 {object} map[string]string "Токен доступа"
// @Failure 400 {object} map[string]string "Ошибка валидации"
// @Failure 401 {object} map[string]string "Неверные учетные данные"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	// Простая валидация
	if req.Name == "" || req.Password == "" {
		http.Error(w, "Имя и пароль обязательны", http.StatusBadRequest)
		return
	}

	token, err := h.authService.Login(req)
	if err != nil {
		// Проверяем тип ошибки
		switch err.(type) {
		case *services.InvalidCredentialsError:
			http.Error(w, err.Error(), http.StatusUnauthorized)
		default:
			http.Error(w, "Ошибка входа", http.StatusInternalServerError)
		}
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

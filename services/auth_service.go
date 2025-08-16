// services/auth_service.go
package services

import (
	"messenger/api/dto"
	"messenger/models"
	"messenger/repo"
	utils "messenger/utils"
)

type AuthService struct {
	userRepo repo.UserRepository
}

func NewAuthService(userRepo repo.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(req dto.RegisterRequest) error {
	// Проверка, существует ли пользователь
	if _, err := s.userRepo.GetUserByName(req.Name); err == nil {
		return &UserAlreadyExistsError{Username: req.Name}
	}

	// Хэшируем пароль
	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	// Создаём пользователя
	user := &models.User{
		ID:       utils.GenerateUserID(),
		Name:     req.Name,
		Password: hashed,
	}

	return s.userRepo.CreateUser(user)
}

func (s *AuthService) Login(req dto.LoginRequest) (string, error) {
	// Получаем пользователя
	user, err := s.userRepo.GetUserByName(req.Name)
	if err != nil {
		return "", &InvalidCredentialsError{}
	}

	// Проверяем пароль
	if !utils.CheckPassword(user.Password, req.Password) {
		return "", &InvalidCredentialsError{}
	}

	// Генерируем токен
	token, err := utils.GenerateJWT(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

// Ошибки
type UserAlreadyExistsError struct {
	Username string
}

func (e *UserAlreadyExistsError) Error() string {
	return "Пользователь с именем " + e.Username + " уже существует"
}

type InvalidCredentialsError struct{}

func (e *InvalidCredentialsError) Error() string {
	return "Неверное имя пользователя или пароль"
}

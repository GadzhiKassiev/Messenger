package dto

// RegisterRequest — данные для регистрации
type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=1"`
	Password string `json:"password" validate:"required,min=6"`
}

// api/dto/login_request.go
package dto

// LoginRequest — данные для входа
type LoginRequest struct {
	Name     string `json:"name" validate:"required,min=1"`
	Password string `json:"password" validate:"required,min=1"`
}

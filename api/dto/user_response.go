// api/dto/user_response.go
package dto

// UserResponse — ответ с данными пользователя
type UserResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

package models

type User struct {
	ID       string `gorm:"primaryKey"`
	Name     string `gorm:"unique;not null"`
	Password string `gorm:"not null"` // хэш пароля
}

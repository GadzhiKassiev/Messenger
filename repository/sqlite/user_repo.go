package sqlite

import (
	"messenger/models"
	"messenger/repo"

	"gorm.io/gorm"
)

type SQLiteUserRepo struct {
	DB *gorm.DB
}

func NewSQLiteUserRepo(db *gorm.DB) repo.UserRepository {
	return &SQLiteUserRepo{DB: db}
}

func (r *SQLiteUserRepo) CreateUser(user *models.User) error {
	return r.DB.Create(user).Error
}

func (r *SQLiteUserRepo) GetUserByName(name string) (*models.User, error) {
	var user models.User
	err := r.DB.Where("name = ?", name).First(&user).Error
	return &user, err
}

func (r *SQLiteUserRepo) GetUserByID(id string) (*models.User, error) {
	var user models.User
	err := r.DB.First(&user, "id = ?", id).Error
	return &user, err
}

func (r *SQLiteUserRepo) GetAllUsers() ([]models.User, error) {
	var users []models.User
	err := r.DB.Select("ID", "Name").Find(&users).Error
	return users, err
}

package repository

import (
    "github.com/ultramunnn/Web-HematBox/be/config/database"
    "github.com/ultramunnn/Web-HematBox/be/internal/model"
)

func CreateUser(user *model.User) error {
	return database.DB.Create(user).Error
}

func GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}

package service

import (
	"github.com/ultramunnn/Web-HematBox/be/config/database" // <-- sesuaikan dgn module path di go.mod
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
)

// GetUserByID mengambil user berdasarkan ID
func GetUserByID(id uint) (*model.User, error) {
	var user model.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func SaveUser(user *model.User) error {
	return database.DB.Save(user).Error
}

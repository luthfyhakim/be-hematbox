package service

import (
	"errors"

	"github.com/ultramunnn/Web-HematBox/be/internal/helper"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

func Register(user *model.User, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(hash)
	return repository.CreateUser(user)
}

func Login(email, password string) (*model.User, string, error) {
	user, err := repository.GetUserByEmail(email)
	if err != nil {
		return nil, "", errors.New("email tidak ditemukan")
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, "", errors.New("password salah")
	}

	token, err := helper.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

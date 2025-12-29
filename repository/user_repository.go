package repository

import (
	"jwt-auth/config"
	"jwt-auth/models"
)

type UserRepository struct {
}

func (repo *UserRepository) Store(user *models.User) error {
	return config.DB.Create(user).Error
}

func (repo *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

package repository

import (
	"jwt-auth/config"
	"jwt-auth/models"
)

type TokenRepository struct {
}

func (repo *TokenRepository) Store(token *models.Token) error {
	return config.DB.Create(token).Error
}

func (repo *TokenRepository) FindByRefreshToken(refreshToken string) (*models.Token, error) {
	var token models.Token
	if err := config.DB.Where("refresh_token = ?", refreshToken).First(&token).Error; err != nil {
		return nil, err
	}
	return &token, nil
}

func (repo *TokenRepository) Delete(token *models.Token) error {
	return config.DB.Delete(token).Error
}

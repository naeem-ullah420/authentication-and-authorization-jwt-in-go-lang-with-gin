package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JwtService struct {
}

func (service *JwtService) GenerateAccessToken(userId uint) (string, error) {
	accessTokenClaims := jwt.MapClaims{
		"user_id": userId,
		"exp":     time.Now().Add(time.Minute * 15).Unix(), // Access token expires in 15 min
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenClaims)
	accessTokenString, err := accessToken.SignedString([]byte("secret"))
	if err != nil {
		return "", err
	}
	return accessTokenString, nil
}

func (service *JwtService) GenerateRefreshToken(userId uint) (string, error) {
	refreshTokenClaims := jwt.MapClaims{
		"user_id": userId,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(), // Refresh token expires in 7 days
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshTokenClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte("secret"))
	if err != nil {
		return "", err
	}
	return refreshTokenString, nil
}

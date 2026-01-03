package service

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JwtService struct {
}

func (service *JwtService) GenerateAccessToken(userId uint, version uint) (string, error) {
	accessTokenClaims := jwt.MapClaims{
		"user_id": userId,
		"version": version,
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

func (service *JwtService) ValidateToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte("secret"), nil
	})
	if err != nil {
		return nil, err
	}
	return token, nil
}

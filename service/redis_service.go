package service

import (
	"jwt-auth/config"
	"jwt-auth/constants"
	"time"
)

type RedisService struct {
}

func (service *RedisService) AddToBlacklist(token string, expiration time.Duration) error {
	return config.RedisClient.Set(config.Ctx, token, "blacklisted", expiration).Err()
}

func (service *RedisService) IsBlacklisted(token string) (bool, error) {
	_, err := config.RedisClient.Get(config.Ctx, token).Result()
	if err != nil {
		return false, nil // Token not found (not blacklisted)
	}
	return true, nil // Token found (blacklisted)
}

func (service *RedisService) StoreResetToken(email string, token string, expiration time.Duration) error {
	return config.RedisClient.Set(config.Ctx, "reset_token:"+token, email, constants.ResetTokenExpiration).Err()
}

func (service *RedisService) GetEmailByResetToken(token string) (string, error) {
	return config.RedisClient.Get(config.Ctx, "reset_token:"+token).Result()
}

func (service *RedisService) DeleteResetToken(token string) error {
	return config.RedisClient.Del(config.Ctx, "reset_token:"+token).Err()
}

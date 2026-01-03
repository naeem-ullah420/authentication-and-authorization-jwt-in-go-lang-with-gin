package service

import (
	"jwt-auth/config"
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

package models

import "gorm.io/gorm"

type Token struct {
	gorm.Model
	RefreshToken string `json:"refresh_token"`
	UserID       uint   `json:"user_id"`
	Version      uint   `json:"version"`
}

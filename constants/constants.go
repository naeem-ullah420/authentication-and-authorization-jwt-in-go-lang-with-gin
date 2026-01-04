package constants

import "time"

const (
	AccessTokenExpiration  = time.Minute * 15
	RefreshTokenExpiration = time.Hour * 24 * 7
	ResetTokenExpiration   = time.Minute * 15
)

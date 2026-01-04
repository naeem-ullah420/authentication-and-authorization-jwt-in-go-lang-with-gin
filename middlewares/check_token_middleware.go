package middlewares

import (
	"fmt"
	"jwt-auth/repository"
	"net/http"

	"strings"

	"jwt-auth/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func CheckTokenMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
			c.Abort()
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		// validate jwt token
		jwtService := service.JwtService{}
		token, err := jwtService.ValidateToken(tokenString)
		fmt.Println(token)
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		userId := uint(token.Claims.(jwt.MapClaims)["user_id"].(float64))
		tokenVersion := uint(token.Claims.(jwt.MapClaims)["version"].(float64))

		// fetch the user
		userRepo := repository.UserRepository{}
		user, _ := userRepo.FindById(userId)
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		if user.TokenVersion != tokenVersion {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// check if the token is blacklisted
		redisService := service.RedisService{}
		isBlacklisted, _ := redisService.IsBlacklisted(tokenString)
		if isBlacklisted {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("auth_user_id", userId)
		c.Set("auth_token_version", tokenVersion)
		c.Set("auth_user", user)
		c.Next()
	}
}

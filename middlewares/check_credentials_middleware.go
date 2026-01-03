package middlewares

import (
	"jwt-auth/repository"
	"jwt-auth/requests"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func CheckCredentialsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		request := c.MustGet("validatedRequest").(requests.LoginRequest)

		userRepo := repository.UserRepository{}
		user, err := userRepo.FindByEmail(request.Email)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid credentials"})
			c.Abort()
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid credentials"})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

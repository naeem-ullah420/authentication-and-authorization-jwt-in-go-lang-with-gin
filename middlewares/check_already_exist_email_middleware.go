package middlewares

import (
	"jwt-auth/repository"
	"jwt-auth/requests"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CheckAlreadyExistEmailMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		request := c.MustGet("validatedRequest").(requests.RegistrationRequest)

		userRepo := repository.UserRepository{}
		user, _ := userRepo.FindByEmail(request.Email)
		if user != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email already exists"})
			c.Abort()
			return
		}

		c.Next()
	}
}

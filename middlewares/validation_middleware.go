package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ValidateRequest[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request T
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			c.Abort()
			return
		}
		c.Set("validatedRequest", request)
		c.Next()
	}
}

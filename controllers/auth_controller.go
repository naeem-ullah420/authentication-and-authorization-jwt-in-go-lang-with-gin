package controllers

import (
	"jwt-auth/helpers"
	"jwt-auth/models"
	"jwt-auth/repository"
	"jwt-auth/requests"
	"jwt-auth/service"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	userRepository  *repository.UserRepository
	tokenRepository *repository.TokenRepository
	jwtService      *service.JwtService
	redisService    *service.RedisService
}

func (controller *AuthController) Register(c *gin.Context) {
	request := c.MustGet("validatedRequest").(requests.RegistrationRequest)

	hashedPassword, _ := helpers.GenerateHashedPassword(request.Password)

	controller.userRepository.Store(&models.User{
		Name:     request.Name,
		Email:    request.Email,
		Password: hashedPassword,
	})

	c.JSON(http.StatusOK, gin.H{"message": "User registered successfully"})

}

func (controller *AuthController) Login(c *gin.Context) {
	user := c.MustGet("user").(*models.User)

	accessTokenString, _ := controller.jwtService.GenerateAccessToken(user.ID, user.TokenVersion)
	refreshTokenString, _ := controller.jwtService.GenerateRefreshToken(user.ID)

	token := models.Token{
		RefreshToken: refreshTokenString,
		UserID:       user.ID,
		Version:      user.TokenVersion,
	}

	_ = controller.tokenRepository.Store(&token)

	c.JSON(http.StatusOK, gin.H{
		"message": "User logged in successfully",
		"data": gin.H{
			"user": gin.H{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
			},
			"access_token":  accessTokenString,
			"refresh_token": refreshTokenString,
		},
	})

}

func (controller *AuthController) Refresh(c *gin.Context) {

}

func (controller *AuthController) GetUserData(c *gin.Context) {
	user := c.MustGet("auth_user").(*models.User)
	c.JSON(http.StatusOK, gin.H{
		"message": "User data fetched successfully",
		"data": gin.H{
			"user": gin.H{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
			},
		},
	})
}

func (controller *AuthController) Logout(c *gin.Context) {
	accessTokenString := c.GetHeader("Authorization")
	accessTokenString = strings.TrimPrefix(accessTokenString, "Bearer ")

	// add the token in redis and blacklist it
	controller.redisService.AddToBlacklist(accessTokenString, time.Minute*15)

	c.JSON(http.StatusOK, gin.H{"message": "User logged out successfully"})
}

func (controller *AuthController) ForgotPassword(c *gin.Context) {
	request := c.MustGet("validatedRequest").(requests.ForgotPasswordRequest)

	user, _ := controller.userRepository.FindByEmail(request.Email)

	if user == nil {
		c.JSON(http.StatusOK, gin.H{"message": "Reset password email sent successfully"})
		return
	}

	// generate a random token
	token, err := helpers.GenerateRandomToken(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// store token in redis
	err = controller.redisService.StoreResetToken(user.Email, token, 15*time.Minute)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store token"})
		return
	}

	// send reset password email
	helpers.SendResetPasswordEmail(user.Email, token)

	c.JSON(http.StatusOK, gin.H{"message": "Reset password email sent successfully"})
}

func (controller *AuthController) ResetPassword(c *gin.Context) {
	request := c.MustGet("validatedRequest").(requests.ResetPasswordRequest)
	token := c.Query("token")

	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token is required"})
		return
	}

	email, _ := controller.redisService.GetEmailByResetToken(token)
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired token"})
		return
	}

	user, _ := controller.userRepository.FindByEmail(email)

	hashedPassword, _ := helpers.GenerateHashedPassword(request.Password)

	user.Password = hashedPassword
	_ = controller.userRepository.Update(user)

	// Invalidate token
	controller.redisService.DeleteResetToken(token)

	c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}

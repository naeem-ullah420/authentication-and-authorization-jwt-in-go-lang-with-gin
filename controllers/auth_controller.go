package controllers

import (
	"jwt-auth/config"
	"jwt-auth/constants"
	"jwt-auth/helpers"
	"jwt-auth/models"
	"jwt-auth/repository"
	"jwt-auth/requests"
	"jwt-auth/service"
	"net/http"
	"strings"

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
	user := c.MustGet("auth_user").(*models.User)
	refreshToken := c.MustGet("refresh_token").(string)

	// Check if the token exists in the database
	storedToken, err := controller.tokenRepository.FindByRefreshToken(refreshToken)
	if err != nil || storedToken == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token not found or revoked"})
		return
	}

	// Generate new tokens
	newAccessToken, _ := controller.jwtService.GenerateAccessToken(user.ID, user.TokenVersion)
	newRefreshToken, _ := controller.jwtService.GenerateRefreshToken(user.ID)

	// Rotate refresh token: delete old, store new
	controller.tokenRepository.Delete(storedToken)

	newToken := models.Token{
		RefreshToken: newRefreshToken,
		UserID:       user.ID,
		Version:      user.TokenVersion,
	}
	controller.tokenRepository.Store(&newToken)

	c.JSON(http.StatusOK, gin.H{
		"message": "access token and refresh token generated successfully",
		"data": gin.H{
			"access_token":  newAccessToken,
			"refresh_token": newRefreshToken,
		},
	})
}

func (controller *AuthController) GetUserData(c *gin.Context) {
	user := c.MustGet("auth_user").(*models.User)
	c.JSON(http.StatusOK, gin.H{
		"message": "user data fetched successfully",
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
	controller.redisService.AddToBlacklist(accessTokenString, constants.AccessTokenExpiration)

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
	token, _ := helpers.GenerateRandomToken(32)

	// store token in redis
	controller.redisService.StoreResetToken(user.Email, token, constants.ResetTokenExpiration)

	// send reset password email
	err := config.SendMail(user.Email, "Reset Password", "reset_password.html", gin.H{
		"Token": token,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email"})
		return
	}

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
	user.TokenVersion += 1
	controller.userRepository.Update(user)

	// Invalidate token
	controller.redisService.DeleteResetToken(token)

	c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}

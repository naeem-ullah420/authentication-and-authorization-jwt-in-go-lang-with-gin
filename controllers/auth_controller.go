package controllers

import (
	"jwt-auth/helpers"
	"jwt-auth/models"
	"jwt-auth/repository"
	"jwt-auth/requests"
	"jwt-auth/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	userRepository  *repository.UserRepository
	tokenRepository *repository.TokenRepository
	jwtService      *service.JwtService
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

}

func (controller *AuthController) ForgotPassword(c *gin.Context) {

}

func (controller *AuthController) ResetPassword(c *gin.Context) {

}

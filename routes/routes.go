package routes

import (
	"jwt-auth/controllers"
	"jwt-auth/middlewares"
	"jwt-auth/requests"

	"github.com/gin-gonic/gin"
)

func InitRoutes(router *gin.Engine) {
	api := router.Group("/api")

	authRoutes := api.Group("/auth")
	authController := new(controllers.AuthController)
	{
		authRoutes.POST("/login", middlewares.ValidateRequest[requests.LoginRequest](), middlewares.CheckCredentialsMiddleware(), authController.Login)
		authRoutes.POST("/register", middlewares.ValidateRequest[requests.RegistrationRequest](), middlewares.CheckAlreadyExistEmailMiddleware(), authController.Register)
		authRoutes.POST("/refresh", authController.Refresh)
		authRoutes.POST("/logout", middlewares.CheckTokenMiddleware(), authController.Logout)
		authRoutes.POST("/forgot-password", authController.ForgotPassword, middlewares.ValidateRequest[requests.ForgotPasswordRequest]())
		authRoutes.POST("/reset-password", authController.ResetPassword, middlewares.ValidateRequest[requests.ResetPasswordRequest]())
		authRoutes.GET("/get-user-data", middlewares.CheckTokenMiddleware(), authController.GetUserData)
	}
}

package main

import (
	"jwt-auth/config"
	"jwt-auth/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	config.LoadConfig()
	config.ConnectDB()
	config.ConnectRedis()
	config.RunMigrations()
	routes.InitRoutes(router)

	router.Run(":" + config.AppConfig.ServerPort)
}

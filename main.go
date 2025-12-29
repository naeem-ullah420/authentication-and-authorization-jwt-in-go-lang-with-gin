package main

import (
	"jwt-auth/config"
	"jwt-auth/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	config.ConnectDB()
	config.RunMigrations()
	routes.InitRoutes(router)

	router.Run(":8081")
}

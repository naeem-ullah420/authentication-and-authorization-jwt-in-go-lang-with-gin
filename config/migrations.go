package config

import (
	"jwt-auth/models"
	"log"
)

func RunMigrations() {
	err := DB.AutoMigrate(&models.User{}, &models.Token{})
	if err != nil {
		log.Fatal("Error running migrations", err)
	}

	log.Println("Migrations run successfully")
}

package config

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	host := "localhost"
	port := "5432"
	dbUser := "postgres"
	dbPassword := "postgres"
	dbName := "jwt_db"

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, dbUser, dbPassword, dbName)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Println("failed to connect postgres database")
		panic("failed to connect postgres database")
	}

	fmt.Println("postgres database connected")
}

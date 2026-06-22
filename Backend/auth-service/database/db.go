package database

import (
	"auth-service/config"
	"auth-service/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		config.App.DBHost, config.App.DBUser, config.App.DBPassword,
		config.App.DBName, config.App.DBPort,
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	db.AutoMigrate(&models.User{}, &models.RefreshToken{})
	DB = db
	log.Println("Database connected")
}

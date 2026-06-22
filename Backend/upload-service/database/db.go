package database

import (
	"fmt"
	"log"
	"upload-service/config"
	"upload-service/models"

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

	db.AutoMigrate(&models.File{})
	DB = db
	log.Println("Database connected")
}

package repository

import (
	"auth-service/database"
	"auth-service/models"
	"time"
)

func CreateRefreshToken(token *models.RefreshToken) error {
	return database.DB.Create(token).Error
}

func FindValidRefreshToken(tokenStr string) (*models.RefreshToken, error) {
	var token models.RefreshToken
	if err := database.DB.Where("token = ? AND expires_at > ?", tokenStr, time.Now()).First(&token).Error; err != nil {
		return nil, err
	}
	return &token, nil
}

func FindRefreshToken(tokenStr string) (*models.RefreshToken, error) {
	var token models.RefreshToken
	if err := database.DB.Where("token = ?", tokenStr).First(&token).Error; err != nil {
		return nil, err
	}
	return &token, nil
}

func DeleteRefreshToken(token *models.RefreshToken) error {
	return database.DB.Delete(token).Error
}

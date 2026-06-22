package repository

import (
	"upload-service/database"
	"upload-service/models"
)

func CreateFile(file *models.File) error {
	return database.DB.Create(file).Error
}

func FindFilesByUser(userID uint) ([]models.File, error) {
	var files []models.File
	if err := database.DB.Where("user_id = ?", userID).Find(&files).Error; err != nil {
		return nil, err
	}
	return files, nil
}

func FindFile(userID uint, fileID int) (*models.File, error) {
	var file models.File
	if err := database.DB.Where("id = ? AND user_id = ?", fileID, userID).First(&file).Error; err != nil {
		return nil, err
	}
	return &file, nil
}

func DeleteFile(file *models.File) error {
	return database.DB.Delete(file).Error
}

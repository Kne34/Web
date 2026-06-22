package services

import (
	"errors"
	"os"
	"upload-service/models"
	"upload-service/repository"
)

var ErrFileNotFound = errors.New("file not found")

func UploadFile(userID uint, filename, path, mimeType string, size int64) (*models.File, error) {
	file := &models.File{
		UserID:   userID,
		Filename: filename,
		Path:     path,
		MimeType: mimeType,
		Size:     size,
	}
	if err := repository.CreateFile(file); err != nil {
		return nil, err
	}
	return file, nil
}

func ListFiles(userID uint) ([]models.File, error) {
	return repository.FindFilesByUser(userID)
}

func GetFile(userID uint, fileID int) (*models.File, error) {
	file, err := repository.FindFile(userID, fileID)
	if err != nil {
		return nil, ErrFileNotFound
	}
	return file, nil
}

func DeleteFile(userID uint, fileID int) error {
	file, err := repository.FindFile(userID, fileID)
	if err != nil {
		return ErrFileNotFound
	}
	os.Remove(file.Path)
	return repository.DeleteFile(file)
}

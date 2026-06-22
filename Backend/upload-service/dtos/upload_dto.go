package dtos

import "upload-service/models"

type UploadResponse struct {
	Message string      `json:"message"`
	File    models.File `json:"file"`
}

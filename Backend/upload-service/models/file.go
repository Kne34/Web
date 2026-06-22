package models

import "gorm.io/gorm"

type File struct {
	gorm.Model
	UserID   uint   `json:"user_id"`
	Filename string `json:"filename"`
	Path     string `json:"path"`
	MimeType string `json:"mime_type"`
	Size     int64  `json:"size"`
}

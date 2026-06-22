package controllers

import (
	"net/http"
	"os"
	"strconv"
	"upload-service/dtos"
	"upload-service/services"

	"github.com/gin-gonic/gin"
)

func getUserID(c *gin.Context) uint {
	id, _ := strconv.ParseUint(c.GetHeader("X-User-ID"), 10, 64)
	return uint(id)
}

func UploadFile(c *gin.Context) {
	userID := getUserID(c)

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error to upload file"})
		return
	}

	os.MkdirAll("./uploads", os.ModePerm)
	savePath := "./uploads/" + file.Filename
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	record, err := services.UploadFile(userID, file.Filename, savePath, file.Header.Get("Content-Type"), file.Size)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create Upload"})
		return
	}

	c.JSON(http.StatusOK, dtos.UploadResponse{Message: "uploaded", File: *record})
}

func ListFiles(c *gin.Context) {
	userID := getUserID(c)

	files, err := services.ListFiles(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch files"})
		return
	}

	c.JSON(http.StatusOK, files)
}

func DownloadFile(c *gin.Context) {
	userID := getUserID(c)
	id, _ := strconv.Atoi(c.Param("id"))

	file, err := services.GetFile(userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	c.FileAttachment(file.Path, file.Filename)
}

func DeleteFile(c *gin.Context) {
	userID := getUserID(c)
	id, _ := strconv.Atoi(c.Param("id"))

	if err := services.DeleteFile(userID, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File Deleted"})
}

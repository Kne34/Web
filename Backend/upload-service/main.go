package main

import (
	"upload-service/config"
	"upload-service/controllers"
	"upload-service/database"

	"github.com/gin-gonic/gin"
)

func main() {
	config.Load()
	database.Connect()

	r := gin.Default()
	r.POST("/files", controllers.UploadFile)
	r.GET("/files", controllers.ListFiles)
	r.GET("/files/:id", controllers.DownloadFile)
	r.DELETE("/files/:id", controllers.DeleteFile)

	r.Run(":" + config.App.Port)
}

package main

import (
	"auth-service/config"
	"auth-service/controllers"
	"auth-service/database"
	"auth-service/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	config.Load()
	database.Connect()

	r := gin.Default()
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)
	r.POST("/refresh", controllers.Refresh)
	r.POST("/logout", controllers.Logout)

	protected := r.Group("/")
	protected.Use(middleware.RequireAuth)
	{
		protected.GET("/profile", controllers.Profile)
	}

	r.Run(":" + config.App.Port)
}

package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

var (
	authServiceURL   string
	uploadServiceURL string
	chatServiceURL   string
	jwtSecret        string
)

func main() {
	godotenv.Load()
	authServiceURL = os.Getenv("AUTH_SERVICE_URL")
	uploadServiceURL = os.Getenv("UPLOAD_SERVICE_URL")
	chatServiceURL = os.Getenv("CHAT_SERVICE_URL")
	jwtSecret = os.Getenv("ACCESS_TOKEN_SECRET")

	r := gin.Default()

	r.Any("/auth/*path", proxyTo(authServiceURL))

	protected := r.Group("/")
	protected.Use(requireAuth)
	{
		protected.Any("/upload/*path", proxyTo(uploadServiceURL))
		protected.Any("/chat/*path", proxyTo(chatServiceURL))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("API Gateway running on :" + port)
	r.Run(":" + port)
}

func requireAuth(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		return
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		return []byte(jwtSecret), nil
	})

	if err != nil || !token.Valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	claims := token.Claims.(jwt.MapClaims)
	if claims["type"] != "access" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token type"})
		return
	}

	userID := fmt.Sprintf("%v", claims["userID"])
	c.Request.Header.Set("X-User-ID", userID)
	c.Next()
}

func proxyTo(target string) gin.HandlerFunc {
	return func(c *gin.Context) {
		remote, err := url.Parse(target)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "invalid upstream URL"})
			return
		}
		proxy := httputil.NewSingleHostReverseProxy(remote)
		c.Request.URL.Path = c.Param("path")
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

package services

import (
	"auth-service/config"
	"auth-service/middleware"
	"auth-service/models"
	"auth-service/repository"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCreds    = errors.New("invalid email or password")
	ErrTokenGeneration = errors.New("error generating tokens")
	ErrInvalidToken    = errors.New("invalid or expired token")
	ErrUserNotFound    = errors.New("user not found")
)

type LoginResult struct {
	AccessToken  string
	RefreshToken string
}

func Register(name, email, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return repository.CreateUser(&models.User{Name: name, Email: email, Password: string(hashed)})
}

func Login(email, password string) (*LoginResult, error) {
	user, err := repository.FindUserByEmail(email)
	if err != nil {
		return nil, ErrInvalidCreds
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCreds
	}

	accessToken, err := middleware.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, ErrTokenGeneration
	}

	refreshToken, err := middleware.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, ErrTokenGeneration
	}

	if err := repository.CreateRefreshToken(&models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(24 * time.Hour * 7),
	}); err != nil {
		return nil, ErrTokenGeneration
	}

	return &LoginResult{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func Refresh(refreshTokenStr string) (string, error) {
	if _, err := repository.FindValidRefreshToken(refreshTokenStr); err != nil {
		return "", ErrInvalidToken
	}

	token, err := jwt.Parse(refreshTokenStr, func(t *jwt.Token) (any, error) {
		return []byte(config.App.RefreshTokenSecret), nil
	})
	if err != nil {
		return "", ErrInvalidToken
	}

	claims := token.Claims.(jwt.MapClaims)
	if claims["type"] != "refresh" {
		return "", ErrInvalidToken
	}

	newAccessToken, err := middleware.GenerateAccessToken(uint(claims["userID"].(float64)))
	if err != nil {
		return "", ErrTokenGeneration
	}

	return newAccessToken, nil
}

func Logout(refreshTokenStr string) error {
	stored, err := repository.FindRefreshToken(refreshTokenStr)
	if err != nil {
		return ErrInvalidToken
	}
	return repository.DeleteRefreshToken(stored)
}

func GetProfile(userID uint) (*models.User, error) {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

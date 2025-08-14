package utils

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang-todo/internal/config"
	"time"
)

func GenerateToken(userID uuid.UUID) (string, error) {

	secret := []byte(config.Conf.JwtSecret)

	claims := jwt.MapClaims{
		"sub": userID.String(),
		"exp": time.Now().Add(time.Hour * 24).Unix(), //expires in 24H
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(secret)
}

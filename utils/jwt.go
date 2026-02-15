package utils

import (
	"errors"
	"net/http"
	"os"
	"rizon-backend/internal/config"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var JwtKey = []byte(os.Getenv("JWT_SECRET"))

type MagicClaims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func GenerateMagicToken(email string) (string, error) {
	claims := jwt.MapClaims{
		"email": email,
		"exp":   time.Now().Add(15 * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JwtKey)
}

func GenerateJWT(user_id string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user_id,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JwtKey)
}

// func VerifyMagicToken(tokenStr string) (string, error) {
// 	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
// 		return JwtKey, nil
// 	})
// 	if err != nil || !token.Valid {
// 		return "", err
// 	}
// 	claims := token.Claims.(jwt.MapClaims)
// 	return claims["email"].(string), nil
// }

func VerifyMagicToken(tokenStr string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &MagicClaims{}, func(token *jwt.Token) (interface{}, error) {
		return JwtKey, nil
	})
	if err != nil || !token.Valid {
		return "", err
	}

	claims, ok := token.Claims.(*MagicClaims)
	if !ok {
		return "", errors.New("invalid token claims")
	}

	return claims.Email, nil
}

func VerifyJwtToken(tokenStr string, cfg *config.Config, c *gin.Context) (string, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(cfg.JWTSecret), nil
	})

	if err != nil || !token.Valid {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid token claims")
	}
	userID, ok := claims["user_id"].(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token Claims"})
		c.Abort()
		return "", errors.New("invalid token claims")
	}

	return userID, nil
}

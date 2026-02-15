package handlers

import (
	"fmt"
	"net/http"
	"rizon-backend/internal/models"
	"rizon-backend/internal/repository"
	"rizon-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegisterUserRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type VerifyMagicLinkRequest struct {
	Token string `json:"token" binding:"required"`
}

func RegisterUserHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterUserRequest

		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}

		user := &models.User{
			Email: req.Email,
		}

		user, err := repository.GetUserByEmail(pool, req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check user"})
			return
		}

		if user == nil {
			user, err = repository.CreateUser(pool, &models.User{Email: req.Email, Username: utils.GenerateUsername(req.Email)})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
				return
			}
		}

		token, err := utils.GenerateMagicToken(user.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate magic token"})
			return
		}

		magicLink := fmt.Sprintf("http://localhost:8080/auth/verify?token=%s", token)

		// if err := utils.SendEmail(user.Email, "Your Magic Link", fmt.Sprintf("Click this link to log in: %s", magicLink)); err != nil {
		// 	fmt.Printf("sendmailError %v", err)
		// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email"})
		// 	return
		// }

		c.JSON(http.StatusOK, gin.H{
			"message":   "Magic link sent to your email",
			"magicLink": magicLink,
		})
	}
}

func VerifyMagicLinkHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req VerifyMagicLinkRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Token is required"})
			return
		}
		email, err := utils.VerifyMagicToken(req.Token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}
		user, err := repository.GetUserByEmail(pool, email)
		if err != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			return
		}
		newJWTtoken, err := utils.GenerateJWT(user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate JWT"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "Authentication successful",
			"user":    user,
			"token":   newJWTtoken,
		})
	}
}

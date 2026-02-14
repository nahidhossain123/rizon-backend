package handlers

import (
	"fmt"
	"net/http"
	"rizon-backend/internal/models"
	"rizon-backend/utils"

	"github.com/gin-gonic/gin"
)

type RegisterUserRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func RegisterUserHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterUserRequest

		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}

		user := &models.User{
			Email: req.Email,
		}

		// user, err := repository.GetUserByEmail(pool, req.Email)
		// if err != nil {
		// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check user"})
		// 	return
		// }

		// if user != nil {
		// 	_, err := repository.CreateUser(pool, user)
		// 	if err != nil {
		// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		// 		return
		// 	}
		// }

		token, err := utils.GenerateMagicToken(user.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate magic token"})
			return
		}

		magicLink := fmt.Sprintf("http://localhost:8080/auth/verify?token=%s", token)

		c.JSON(http.StatusOK, gin.H{
			"message": "Magic link sent to your email",
			"link":    magicLink,
		})
	}
}

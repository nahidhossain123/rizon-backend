package handlers

import (
	"fmt"
	"net/http"
	"rizon-backend/internal/models"
	"rizon-backend/internal/repository"
	"rizon-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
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
		fmt.Printf("check %v", req)
		if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
			c.JSON(400, gin.H{"error": "invalid request"})
			return // Stop execution here!
		}

		user := &models.User{
			Email: req.Email,
		}

		user, err := repository.GetUserByEmail(pool, req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check user"})
			return
		}

		token, err := utils.GenerateMagicToken(req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate magic token"})
			return
		}

		if user == nil {
			user, err = repository.CreateUser(pool, &models.User{Email: req.Email, Username: utils.GenerateUsername(req.Email), Token: token, Used: false})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
				return
			}
		} else {
			user, err = repository.UpdateUser(pool, &models.User{Email: user.Email, Token: token, Used: false})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user token"})
				return
			}
		}

		magicLink := fmt.Sprintf("http://192.168.0.104:3000/auth/login?token=%s", token)
		// if err := utils.SendEmail(user.Email, "Your Magic Link", fmt.Sprintf("Click this link to log in: %s", magicLink)); err != nil {
		// 	fmt.Printf("sendmailError %v", err)
		// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email"})
		// 	return
		// }

		c.JSON(http.StatusOK, gin.H{
			"message": "Magic link sent to your email",
			"link":    magicLink,
		})
	}
}

func LoginUserHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		// Get token from query param
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing token"})
			return
		}

		// Redirect to app deep link
		c.Redirect(http.StatusFound, "rizon://auth?token="+token)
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
		fmt.Printf("user %v, err %v", user, err)
		if err != nil || user == nil || user.Used {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or already used token"})
			return
		}

		user, err = repository.UpdateUser(pool, &models.User{Email: email, Token: req.Token, Used: true})
		if err != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Failed to update user"})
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

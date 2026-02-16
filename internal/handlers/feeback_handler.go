package handlers

import (
	"net/http"
	"rizon-backend/internal/models"
	"rizon-backend/internal/repository"
	"rizon-backend/internal/slack"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FeedbackRequest struct {
	Feedback string `json:"feedback" binding:"required"`
}

func CreateFeedbackHandler(pool *pgxpool.Pool, mockClient *slack.MockClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req FeedbackRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		userId, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID not found in context"})
			return
		}
		user, err := repository.GetUserById(pool, userId.(string))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
			return
		}
		feedback := &models.Feedback{
			UserID:   user.ID,
			Feedback: req.Feedback,
		}
		createdFeedback, err := repository.CreateFeedback(pool, feedback)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		mockClient.SendMessage("#feedback", "New feedback received: "+req.Feedback)
		c.JSON(http.StatusOK, gin.H{
			"message": "Feedback submitted successfully",
			"data":    createdFeedback,
		})
	}
}

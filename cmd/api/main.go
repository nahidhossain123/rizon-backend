package main

import (
	"fmt"
	"rizon-backend/internal/config"
	"rizon-backend/internal/database"
	"rizon-backend/internal/handlers"
	"rizon-backend/internal/middleware"
	"rizon-backend/internal/slack"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegisterUserRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func main() {
	var cfg *config.Config
	var err error

	cfg, err = config.LoadConfig()
	if err != nil {
		fmt.Println("Error loading config:", err)
		return
	}
	var pool *pgxpool.Pool

	pool, err = database.ConnectDB(cfg.DatabaseURL)
	if err != nil {
		fmt.Println("Error connecting to the database:", err)
		return
	}
	defer pool.Close()
	var router *gin.Engine = gin.Default()
	router.SetTrustedProxies(nil)

	mockClient := slack.NewMockClient()
	rl := middleware.NewRateLimiter()
	router.POST("/auth/register",
		rl.Limit(1*time.Minute, func(c *gin.Context) string {
			return "ip:" + c.ClientIP()
		}),
		rl.Limit(2*time.Minute, func(c *gin.Context) string {
			var body RegisterUserRequest
			if err := c.ShouldBindBodyWith(&body, binding.JSON); err != nil {
				return ""
			}
			return "email:" + body.Email
		}),
		handlers.RegisterUserHandler(pool))
	router.GET("/auth/login", handlers.LoginUserHandler(pool))
	router.POST("/auth/verify", handlers.VerifyMagicLinkHandler(pool))

	v1 := router.Group("/rizon/api/v1")
	v1.Use(middleware.AuthMiddleware(cfg))
	{
		v1.POST("/feedback", handlers.CreateFeedbackHandler(pool, mockClient))
	}

	router.Run(":3000")

}

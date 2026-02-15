package main

import (
	"fmt"
	"rizon-backend/internal/config"
	"rizon-backend/internal/database"
	"rizon-backend/internal/handlers"
	"rizon-backend/internal/middleware"
	"rizon-backend/internal/slack"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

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

	router.POST("/auth/register", handlers.RegisterUserHandler(pool))
	router.POST("/auth/verify", handlers.VerifyMagicLinkHandler(pool))

	v1 := router.Group("/rizon/api/v1")
	v1.Use(middleware.AuthMiddleware(cfg))
	{
		v1.POST("/feedback", handlers.CreateFeedbackHandler(pool, mockClient))
	}

	router.Run(":3000")

}

package main

import (
	"fmt"
	"rizon-backend/internal/config"
	"rizon-backend/internal/database"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	var cfg *config.Config
	var err error

	cfg, error = config.LoadConfig()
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
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":  "Rizon API running",
			"status":   "Success",
			"database": "Connected",
		})
	})
	router.Run(":3000", cfg.Port)

	fmt.Println("Hello World")
}

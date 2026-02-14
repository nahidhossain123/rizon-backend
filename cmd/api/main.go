package main

import (
	"rizon-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// var cfg *config.Config
	// var err error

	// cfg, err = config.LoadConfig()
	// if err != nil {
	// 	fmt.Println("Error loading config:", err)
	// 	return
	// }
	// var pool *pgxpool.Pool
	// pool, err = database.ConnectDB(cfg.DatabaseURL)
	// if err != nil {
	// 	fmt.Println("Error connecting to the database:", err)
	// 	return
	// }
	// defer pool.Close()
	var router *gin.Engine = gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
	router.POST("/auth/register", handlers.RegisterUserHandler())

	router.Run(":3000")

}

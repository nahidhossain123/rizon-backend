package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	var router *gin.Engine = gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Rizon API running",
			"status":  "Success",
		})
	})
	router.Run(":3000")

	fmt.Println("Hello World")
}

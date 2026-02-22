package main

import (
	"example/backend/database"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// serve static files using gin
	router := gin.Default()
	router.Static("/assets", "../frontend/public")

	// return our connection test through our api
	router.GET("/api/test", func(c *gin.Context) {
		items, err := database.GetItems(1)
		if err != nil {
			log.Print(err)
		}
		c.JSON(http.StatusOK, items)

	})

	// Listen and serve on 0.0.0.0:8080
	router.Run(":8080")
}

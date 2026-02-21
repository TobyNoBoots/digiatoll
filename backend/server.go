package main

import (
	"example/backend/database"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// serve static files using gin
	router := gin.Default()
	router.Static("/assets", "../frontend/public")

	// return our connection test through our api
	router.GET("/api/test", func(c *gin.Context) {
		var result = database.ConnectionTest()
		c.JSON(http.StatusOK, result)
	})

	// Listen and serve on 0.0.0.0:8080
	router.Run(":8080")
}

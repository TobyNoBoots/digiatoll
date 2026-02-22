package main

import (
	"digiatoll/backend/gameplay"

	"github.com/gin-gonic/gin"
)

func main() {
	// serve static files using gin
	router := gin.Default()
	router.SetTrustedProxies([]string{"172.22.0.2"})

	router.Static("/assets", "../frontend/public")

	router.POST("/api/cast", gameplay.Cast)

	// Listen and serve on 0.0.0.0:8080
	router.Run(":8080")
}

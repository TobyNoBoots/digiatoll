package main

import (
	"example/backend/database"
	"github.com/gin-gonic/gin"
)

func main() {
	// serve static files using gin
	router := gin.Default()
  	router.Static("/assets", "../frontend/public")

  	// Listen and serve on 0.0.0.0:8080
  	router.Run(":8080")


	var result = database.ConnectionTest()

	println(result)
}


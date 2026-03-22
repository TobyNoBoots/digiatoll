package main

import (
	"digiatoll/backend/account"
	"digiatoll/backend/database"
	"digiatoll/backend/gameplay"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// set up the database connection pool
	database.LoadEnv()
	if err := database.Database(); err != nil {
		panic(err)
	}

	// serve static files using gin
	router := gin.Default()
	router.SetTrustedProxies([]string{"172.22.0.1", "172.17.0.1:8080/", "192.168.2.132"})

	router.Static("/assets", "../frontend/public")

	router.POST("/api/cast", gameplay.Cast)
	router.POST("/api/user/signup", account.SignUp)
	router.POST("/api/user/signin", account.SignIn)
	router.POST("/api/user/getinventory", account.GetInventory)
	router.POST("/api/user/setinventory", account.SetInventory)
	router.GET("/api/getAreas", func(c *gin.Context) {
		areas, areaErr := database.GetAreas()

		// print an error if we get one
		if areaErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": areaErr.Error()})
			return
		}
		c.JSON(http.StatusOK, areas)
	})

	router.POST("/api/getItem", func(c *gin.Context) {
		type ItemRequest struct {
			ItemId int
		}

		var request ItemRequest

		// make sure the request is correct
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item id"})
			return
		}

		item, err := database.GetItembyId(request.ItemId)

		// print an error if we get one
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, item)
	})

	// Listen and serve on 0.0.0.0:8080
	router.Run(":8080")
}

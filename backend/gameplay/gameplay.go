package gameplay

import (
	"digiatoll/backend/database"
	"digiatoll/backend/types"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// construct the JSON requests
type CastRequest struct {
	Id int `json:"areaId" binding:"required"` //this specifies which JSON is valid in a request. In this case, it will look for "areaId" when determining if the provided JSON is valid
}

// TODO set this up so the RNG can be manipulated based on the user's equipment
func weightedChance() int {
	// generate a number
	n := rand.Intn(100)

	// create a switch case for our percentages
	switch {
	case n < 50:
		return 99
	case n < 75:
		return 0 //trash was caught
	case n < 95:
		return 1 //fish was caught
	default:
		return 2 //treasure was caught
	}
}

// cast the line and return a catch
func Cast(c *gin.Context) {
	var request CastRequest

	// check if the request contains the areaId. if it doesn't, return an error
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid areaId"})
		return
	}

	itemType := weightedChance()

	// if we get 99 (ie: no item caught) return nothing
	if itemType == 99 {
		var nothing types.Item
		nothing.ItemType = 99
		c.JSON(http.StatusOK, nothing)
		return
	}

	items, itemErr := database.GetItems(request.Id, itemType)

	// print an error if we get one
	if itemErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": itemErr})
	}

	if len(items) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "The requested area does not exist",
		})
		return
	}
	// randomly select an index from the array and return it
	catch := items[rand.Intn(len(items))]

	userId := "586d2246-c300-4132-8890-6b389cdecf5a"
	database.AddItemToInventory(userId, strconv.Itoa(catch.Id))

	c.JSON(http.StatusOK, catch)

}

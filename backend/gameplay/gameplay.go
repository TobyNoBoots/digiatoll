package gameplay

import (
	"digiatoll/backend/database"
	"digiatoll/backend/types"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// construct the JSON requests
type CastRequest struct {
	AreaId          int    `json:"areaId" binding:"required"` //this specifies which JSON is valid in a request. In this case, it will look for "areaId" when determining if the provided JSON is valid
	EquippedRodStat int    `json:"rodStat"`
	EquippedRodUuid string `json:"rodUuid"`
}

type SellRequest struct {
	SlotId int `json:"slotId" binding:"required"`
}

type BuyRequest struct {
	EquipmentId int `json:"equipmentId" binding:"required"`
}

type EquipRequest struct {
	EquipmentUuid string `json:"equipmentUuid" binding:"required"`
}

func weightedChance(equipmentModifier int) int {
	// generate a number
	n := rand.Intn(100)

	// the stat from the users equipment
	n += equipmentModifier

	// add a clamp to avoid the number going out of range
	if n < 0 {
		n = 0
	}
	if n > 99 {
		n = 99
	}

	// create a switch case for our percentages
	switch {
	case n < 60:
		return 1 // fish
	case n < 90:
		return 0 // trash
	default:
		return 2 // treasure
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

	// define the equipment modifier
	equipmentModifier := request.EquippedRodStat

	itemType := weightedChance(equipmentModifier)

	// add a slight delay to make catching less "spammy"
	time.Sleep(350 * time.Millisecond)
	// if we get -1 (ie: no item caught) return nothing
	if itemType == -1 {
		var nothing types.Item
		nothing.ItemType = -1

		c.JSON(http.StatusOK, nothing)
		return
	}

	items, itemErr := database.GetItems(request.AreaId, itemType)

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

	userId := c.GetString("userId")
	database.AddItemToInventory(userId, strconv.Itoa(catch.Id))

	expGained := catch.AreaId - 1 + catch.ItemType

	if expGained == 0 {
		expGained = 1
	}

	userLevel, _, err := database.GetUserLvl(userId)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting user level"})
		return
	}

	requiredExp, err := CalculateExpForNextLevel(float64(userLevel))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error calculating required exp"})
		return
	}

	err = database.AddExp(userId, expGained, requiredExp)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error adding exp"})
		return
	}

	err = database.UpdateDurability(request.EquippedRodUuid)

	c.JSON(http.StatusOK, catch)

}

// sell an item
func Sell(c *gin.Context) {
	var request SellRequest

	// check if the request contains the slotId. if it doesn't, return an error
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid slotId"})
		return
	}

	// grab the userid from the JWT
	userId := c.GetString("userId")

	// sell the item
	err := database.SellItem(userId, request.SlotId)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success!"})

}

// buy equipment
func Buy(c *gin.Context) {
	var request BuyRequest

	// check if the request contains the equipmentId. if it doesn't, return an error
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid equipmentId"})
		return
	}

	// grab the userid from the JWT
	userUuid := c.GetString("userId")

	// buy the item
	err := database.BuyEquipment(userUuid, request.EquipmentId)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success!"})

}

// equip equipment
func Equip(c *gin.Context) {
	var request EquipRequest

	// check if the request contains the equipmentUuid. if it doesn't, return an error
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid equipmentId"})
		return
	}

	// grab the userid from the JWT
	userUuid := c.GetString("userId")

	// equip the item
	err := database.EquipEquipmentItem(userUuid, request.EquipmentUuid)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success!"})
}

func Unequip(c *gin.Context) {
	// grab the userid from the JWT
	userUuid := c.GetString("userId")

	err := database.UnequipEquipmentItem(userUuid)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Success!"})
}

// get the shop stock
func GetShopStock(c *gin.Context) {

	// grab the equipment array
	shopStock, err := database.GetEquipment()

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"stock": shopStock})
}

// calculate the exp required for next level
func CalculateExpForNextLevel(currentLevel float64) (int, error) {
	// starting exp (all players start with 10)
	var baseExp float64 = 10

	// rate to grow the number at
	var growthRate float64 = 1.1

	// max level
	var maxLevel float64 = 100

	// if player has reached the max level, return an error
	if currentLevel >= maxLevel {
		return 0, fmt.Errorf("Max level reached!")
	}

	// the formula to calculate the exp required for the next level
	requiredExp := baseExp * math.Pow(growthRate, currentLevel-1)

	// make it a whole number
	requiredExp = math.Floor(requiredExp)

	return int(requiredExp), nil
}

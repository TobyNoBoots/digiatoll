package database

// This is where I'll keep my database related functions

import (
	// Provides SQL database functionality

	"database/sql"
	"fmt" // For printing messages
	"log" // For logging errors
	"os"

	// For loading .env files
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // Import pq for PostgreSQL driver
)

// type constructors
// uppercase field names means they are exported
type Item struct {
	Id          int
	Name        string
	ItemType    int
	Description string
	Sprite      string
	Sellprice   float32
	AreaId      int
}

type Area struct {
	Id          int
	Name        string
	Description string
	Sprite      string
}

// return the connection string
func connect() string {
	// load the .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	// define the parameters for the connection string from the .env
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_DATABASE")

	// Define the connection string with PostgreSQL credentials
	connStr := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable", dbHost, dbUser, dbPass, dbName)

	return connStr
}

// this function will return all the rows in the item table that corrospond to the area id
func GetItems(areaId int, itemType int) ([]Item, error) {
	connStr := connect()

	// Open a database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		result := err.Error()
		fmt.Println(result)
	}
	defer db.Close()

	//initalize the items array
	var items []Item
	// query the database
	rows, err := db.Query("SELECT * FROM data.item WHERE areaId = $1 AND type = $2", areaId, itemType)

	if err != nil {
		fmt.Println(err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	// push each row to the items array
	for rows.Next() {
		var item Item
		// Scan each column into the struct fields
		if err := rows.Scan(&item.Id, &item.Name, &item.ItemType, &item.Description, &item.Sprite, &item.Sellprice, &item.AreaId); err != nil {
			return nil, fmt.Errorf("row scan: %w", err)
		}
		items = append(items, item)
	}
	return items, err
}

// return all the areas
func GetAreas() ([]Area, error) {
	connStr := connect()

	// Open a database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		result := err.Error()
		fmt.Println(result)
	}
	defer db.Close()

	//initalize the area array
	var areas []Area
	// query the database
	rows, err := db.Query("SELECT * FROM data.area")

	if err != nil {
		fmt.Println(err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	// push each row to the items array
	for rows.Next() {
		var area Area
		// Scan each column into the struct fields
		if err := rows.Scan(&area.Id, &area.Name, &area.Description, &area.Sprite); err != nil {
			return nil, fmt.Errorf("row scan: %w", err)
		}
		areas = append(areas, area)
	}
	return areas, err
}

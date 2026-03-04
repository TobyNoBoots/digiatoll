package database

// This is where I'll keep my database related functions

import (
	// Provides SQL database functionality

	"database/sql"
	"digiatoll/backend/types"
	"fmt" // For printing messages
	"log" // For logging errors
	"os"

	// For loading .env files
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // Import pq for PostgreSQL driver
)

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
func GetItems(areaId int, itemType int) ([]types.Item, error) {
	connStr := connect()

	// Open a database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		result := err.Error()
		fmt.Println(result)
	}
	defer db.Close()

	//initalize the items array
	var items []types.Item
	// query the database
	rows, err := db.Query("SELECT * FROM data.item WHERE areaId = $1 AND type = $2", areaId, itemType)

	if err != nil {
		fmt.Println(err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	// push each row to the items array
	for rows.Next() {
		var item types.Item
		// Scan each column into the struct fields
		if err := rows.Scan(&item.Id, &item.Name, &item.ItemType, &item.Description, &item.Sprite, &item.Sellprice, &item.AreaId); err != nil {
			return nil, fmt.Errorf("row scan: %w", err)
		}
		items = append(items, item)
	}
	return items, err
}

// return all the areas
func GetAreas() ([]types.Area, error) {
	connStr := connect()

	// Open a database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		result := err.Error()
		fmt.Println(result)
	}
	defer db.Close()

	//initalize the area array
	var areas []types.Area
	// query the database
	rows, err := db.Query("SELECT * FROM data.area")

	if err != nil {
		fmt.Println(err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	// push each row to the items array
	for rows.Next() {
		var area types.Area
		// Scan each column into the struct fields
		if err := rows.Scan(&area.Id, &area.Name, &area.Description, &area.Sprite); err != nil {
			return nil, fmt.Errorf("row scan: %w", err)
		}
		areas = append(areas, area)
	}
	return areas, err
}

func CreateUser(username string, hashpass64 string, salt64 string) (string, error) {
	message := ""

	connStr := connect()

	// Open a database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		result := err.Error()
		fmt.Println(result)
	}
	defer db.Close()

	// create the insert sql
	insertSQL := `INSERT INTO data.users (username, passwordhash, passwordsalt) VALUES ($1, $2, $3)`

	// insert the new data
	_, err = db.Exec(insertSQL, username, hashpass64, salt64)

	if err != nil {
		message = fmt.Sprintf("Failed to create user: %v", err)
	} else {
		message = "User created successfully!"
	}

	return message, err
}

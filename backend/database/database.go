package database

// This is where I'll keep my database related functions

import (
	// Provides SQL database functionality

	"database/sql"
	"digiatoll/backend/types"
	"errors"
	"fmt" // For printing messages
	"log" // For logging errors
	"os"

	// For loading .env files
	"github.com/joho/godotenv"
	"github.com/lib/pq"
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

// create a user
func CreateUser(username string, hashpass64 string, salt64 string) (string, error) {
	connStr := connect()

	// Open a database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		result := err.Error()
		fmt.Println(result)
	}
	defer db.Close()

	// create the insert sql
	insertSQL := `INSERT INTO data.users (username, passwordhash, passwordsalt) VALUES ($1, $2, $3) RETURNING id`

	var uuid string

	// insert the new data and return the user id of the newly created entry
	err = db.QueryRow(insertSQL, username, hashpass64, salt64).Scan(&uuid)

	if err != nil {
		// if the error was for a duplicate user, alert the user
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "null", fmt.Errorf("username already exists: %v", username)
		} else {
			return "null", fmt.Errorf("Failed to create user: %v", err)
		}
	}

	return uuid, err
}

// grab a user's hash and salt for authentication
func FetchUserLogin(username string) (string, string, error) {
	// set up the variables to hold the hash and salt
	var salt string
	var hash string
	connStr := connect()

	// Open a database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return "", "", fmt.Errorf("opening DB connection: %w", err)
	}
	defer db.Close()

	// query the database and return the hash and salt if the user exits
	rows, err := db.Query("SELECT passwordhash, passwordsalt FROM data.users WHERE username = $1", username)

	if err != nil {
		return "null", "null", fmt.Errorf("error!")
	}

	defer rows.Close() // Ensure connection closes after function ends

	for rows.Next() {
		// copy the information from the rows to our variables
		if err = rows.Scan(&hash, &salt); err != nil {
			return "null", "null", fmt.Errorf("row scan: %w", err)
		}
	}

	// return the hash and salt
	return hash, salt, err

}

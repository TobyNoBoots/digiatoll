package database

// This is where I'll keep my database related functions

import (
	"database/sql" // Provides SQL database functionality
	"fmt"          // For printing messages
	"log"          // For logging errors
	"os"

	"github.com/joho/godotenv" // For loading .env files
	_ "github.com/lib/pq"      // Import pq for PostgreSQL driver
)

func ConnectionTest() (result string) {
	// load the .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	// define the parameters the connection string from the .env
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_DATABASE")

	// Define the connection string with PostgreSQL credentials
	connStr := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable", dbHost, dbUser, dbPass, dbName)

	// Open a database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		result = err.Error()
	}
	defer db.Close() // Ensure connection closes after function ends

	// Ping to confirm connection
	err = db.Ping()
	if err != nil {
		result = err.Error()
	} else {
		result = "Connected to PostgreSQL successfully!"
	}

	return result
}

package main

import (
	"example/backend/database"
)

func main() {
	var result = database.ConnectionTest()

	println(result)
}

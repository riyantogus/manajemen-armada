package main

import (
	"fmt"
	"manajemen-armada/internal/database"
)

func main() {
	db := database.SetupDatabaseConnection()
	defer database.CloseDatabaseConnection(db)

	fmt.Println("Hi..")
}

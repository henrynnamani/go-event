package main

import (
	"database/sql"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a migration direction: 'up' or 'down' ")
	}

	direction := os.Args[1]

	db, err := sql.Open("sqlite", "./data/db")

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	instance, err := sqlite3.withInstance()
}

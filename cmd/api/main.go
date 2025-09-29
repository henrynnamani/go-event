package main

import (
	"database/sql"
	"event-go/cmd/internal/database"
	"event-go/cmd/internal/env"
	"log"
)

type application struct {
	port      int
	jwtSecret string
	models    database.Models
}

func main() {
	db, err := sql.Open("sqlite3", "./data.db")

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	models := database.NewModels(db)

	app := &application{
		port:      env.getEnvInt("PORT", 8080),
		jwtSecret: env.getEnvString("JWT_SECRET", "strong-jwt-secret"),
	}
}

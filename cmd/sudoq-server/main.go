package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"sudoq/internal/server/api"
	"sudoq/internal/server/db"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load("/etc/sudoq/.env.server"); err != nil {
		log.Fatalf("Failed to get .env : %s", err.Error())
	}
	// Database connection
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/sudoq?sslmode=disable"
	}

	database, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := database.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Initialize database layer
	store := db.NewStore(database)

	// Initialize API router
	router := api.NewRouter(store)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting sudoq-server on port %s", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

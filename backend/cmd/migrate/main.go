package main

import (
	"log"
	"os"

	"test-sharing-vision-backend/internal/config"
	"test-sharing-vision-backend/internal/database"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}
	if direction != "up" && direction != "down" {
		log.Fatalf("invalid direction %q: use 'up' or 'down'", direction)
	}

	cfg := config.Load()

	if direction == "up" {
		if err := database.EnsureDatabase(cfg); err != nil {
			log.Fatalf("ensure database failed: %v", err)
		}
	}

	db, err := database.Connect(cfg, true)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db, "migrations", direction); err != nil {
		log.Fatalf("migration %s failed: %v", direction, err)
	}

	log.Printf("migration %s completed successfully", direction)
}

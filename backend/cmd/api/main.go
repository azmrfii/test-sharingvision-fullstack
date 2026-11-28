package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"test-sharing-vision-backend/internal/config"
	"test-sharing-vision-backend/internal/database"
	"test-sharing-vision-backend/internal/handler"
	"test-sharing-vision-backend/internal/middleware"
	"test-sharing-vision-backend/internal/repository"
)

func main() {
	cfg := config.Load()

	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := database.EnsureDatabase(cfg); err != nil {
			log.Fatalf("ensure database failed: %v", err)
		}
	}

	db, err := database.Connect(cfg, true)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := database.RunMigrations(db, "migrations", "up"); err != nil {
			log.Fatalf("auto migration failed: %v", err)
		}
	}

	repo := repository.NewArticleRepository(db)
	articleHandler := handler.NewArticleHandler(repo)

	mux := http.NewServeMux()
	articleHandler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      middleware.CORS(cfg.CORSOrigin, mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("server running on :%s", cfg.AppPort)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"encoding/json"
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

func buildHandler(cfg config.Config) http.Handler {
	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := database.EnsureDatabase(cfg); err != nil {
			log.Printf("ensure database failed: %v", err)
			return errorHandler(err)
		}
	}

	db, err := database.Connect(cfg, true)
	if err != nil {
		log.Printf("database connection failed: %v", err)
		return errorHandler(err)
	}

	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := database.EnsurePostsTable(db); err != nil {
			log.Printf("auto migration failed: %v", err)
			return errorHandler(err)
		}
	}

	repo := repository.NewArticleRepository(db)
	articleHandler := handler.NewArticleHandler(repo)

	mux := http.NewServeMux()
	articleHandler.RegisterRoutes(mux)

	return middleware.CORS(cfg.CORSOrigin, mux)
}

func errorHandler(initErr error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":  "Gagal menginisialisasi koneksi database",
			"detail": initErr.Error(),
		})
	})
}

func main() {
	cfg := config.Load()

	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      buildHandler(cfg),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("server running on :%s", cfg.AppPort)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

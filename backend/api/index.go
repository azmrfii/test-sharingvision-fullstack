package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"

	"test-sharing-vision-backend/internal/config"
	"test-sharing-vision-backend/internal/database"
	"test-sharing-vision-backend/internal/handler"
	"test-sharing-vision-backend/internal/middleware"
	"test-sharing-vision-backend/internal/repository"
)

var (
	initMu     sync.Mutex
	appHandler http.Handler
)

func getHandler() (http.Handler, error) {
	initMu.Lock()
	defer initMu.Unlock()

	if appHandler != nil {
		return appHandler, nil
	}

	cfg := config.Load()

	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := database.EnsureDatabase(cfg); err != nil {
			return nil, err
		}
	}

	db, err := database.Connect(cfg, true)
	if err != nil {
		return nil, err
	}

	if os.Getenv("AUTO_MIGRATE") == "true" {
		_, err = db.Exec(`
			CREATE TABLE IF NOT EXISTS posts (
				id INT AUTO_INCREMENT PRIMARY KEY,
				title VARCHAR(200) NOT NULL,
				content TEXT NOT NULL,
				category VARCHAR(100) NOT NULL,
				created_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
				status VARCHAR(100) NOT NULL
			)
		`)
		if err != nil {
			return nil, err
		}
	}

	repo := repository.NewArticleRepository(db)
	articleHandler := handler.NewArticleHandler(repo)

	mux := http.NewServeMux()
	articleHandler.RegisterRoutes(mux)

	appHandler = middleware.CORS(cfg.CORSOrigin, mux)
	return appHandler, nil
}

func Handler(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("panic recovered: %v", rec)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": "Internal panic",
				"panic": rec,
			})
		}
	}()

	h, err := getHandler()
	if err != nil {
		log.Printf("init error: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error":  "Gagal menginisialisasi koneksi database",
			"detail": err.Error(),
		})
		return
	}
	h.ServeHTTP(w, r)
}

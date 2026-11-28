package api

import (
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
	initOnce   sync.Once
	appHandler http.Handler
	initErr    error
)

func initApp() {
	cfg := config.Load()

	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := database.EnsureDatabase(cfg); err != nil {
			initErr = err
			return
		}
	}

	db, err := database.Connect(cfg, true)
	if err != nil {
		initErr = err
		return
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
			initErr = err
			return
		}
	}

	repo := repository.NewArticleRepository(db)
	articleHandler := handler.NewArticleHandler(repo)

	mux := http.NewServeMux()
	articleHandler.RegisterRoutes(mux)

	appHandler = middleware.CORS(cfg.CORSOrigin, mux)
}

func Handler(w http.ResponseWriter, r *http.Request) {
	initOnce.Do(initApp)
	if initErr != nil {
		log.Printf("init error: %v", initErr)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"Gagal menginisialisasi koneksi database"}`))
		return
	}
	appHandler.ServeHTTP(w, r)
}

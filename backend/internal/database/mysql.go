package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"test-sharing-vision-backend/internal/config"
)

func Connect(cfg config.Config, includeDB bool) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.DSN(includeDB))
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	var pingErr error
	for i := 0; i < 10; i++ {
		if pingErr = db.Ping(); pingErr == nil {
			return db, nil
		}
		time.Sleep(2 * time.Second)
	}

	db.Close()
	return nil, fmt.Errorf("ping mysql: %w", pingErr)
}

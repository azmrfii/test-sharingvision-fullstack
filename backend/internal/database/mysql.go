package database

import (
	"context"
	"crypto/tls"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/go-sql-driver/mysql"
	"test-sharing-vision-backend/internal/config"
)

var tlsOnce sync.Once

func registerTLS(host string) {
	tlsOnce.Do(func() {
		_ = mysql.RegisterTLSConfig("tidb", &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: host,
		})
	})
}

func Connect(cfg config.Config, includeDB bool) (*sql.DB, error) {
	if cfg.DBTLS != "" && cfg.DBTLS != "false" {
		registerTLS(cfg.DBHost)
	}

	db, err := sql.Open("mysql", cfg.DSN(includeDB))
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	attempts := 10
	if os.Getenv("VERCEL") != "" {
		attempts = 1
	}

	var pingErr error
	for i := 0; i < attempts; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		pingErr = db.PingContext(ctx)
		cancel()
		if pingErr == nil {
			return db, nil
		}
		if i+1 < attempts {
			time.Sleep(2 * time.Second)
		}
	}

	db.Close()
	return nil, fmt.Errorf("ping mysql: %w", pingErr)
}

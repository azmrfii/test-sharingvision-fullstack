package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort    string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBTLS      string
	CORSOrigin string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		AppPort:    getEnv("APP_PORT", getEnv("PORT", "8080")),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "article"),
		DBTLS:      getEnv("DB_TLS", "false"),
		CORSOrigin: getEnv("CORS_ORIGIN", "*"),
	}
}

func (c Config) DSN(includeDB bool) string {
	dbName := ""
	if includeDB {
		dbName = c.DBName
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true&timeout=5s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, dbName,
	)

	if c.DBTLS != "" && c.DBTLS != "false" {
		if c.DBTLS == "true" {
			dsn += "&tls=tidb"
		} else {
			dsn += "&tls=" + c.DBTLS
		}
	}

	return dsn
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

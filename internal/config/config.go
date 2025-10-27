package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort   string
	AppEnv    string
	DBDsn     string
	JWTSecret string
}

func Load() Config {
	_ = godotenv.Load() // loads .env if present; non-fatal if missing

	cfg := Config{
		AppPort:   getEnv("APP_PORT", "8080"),
		AppEnv:    getEnv("APP_ENV", "dev"),
		DBDsn:     mustEnv("DB_DSN"),
		JWTSecret: mustEnv("JWT_SECRET"),
	}
	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing required env var: %s", key)
	}
	return v
}

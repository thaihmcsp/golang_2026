package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Env               string
	APIPort           string
	DatabaseDSN       string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	RabbitMQURL       string
	JWTSecret         string
	JWTTTLMinutes     int
	BcryptCost        int
	BulkImportWorkers int
}

func Load() Config {
	_ = godotenv.Load()
	return Config{
		Env:               get("APP_ENV", "local"),
		APIPort:           get("API_PORT", "8080"),
		DatabaseDSN:       get("DATABASE_DSN", "host=localhost user=capstone password=capstone dbname=capstone port=5432 sslmode=disable TimeZone=UTC"),
		RedisAddr:         get("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     get("REDIS_PASSWORD", ""),
		RedisDB:           getInt("REDIS_DB", 0),
		RabbitMQURL:       get("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		JWTSecret:         get("JWT_SECRET", "local-secret"),
		JWTTTLMinutes:     getInt("JWT_TTL_MINUTES", 1440),
		BcryptCost:        getInt("BCRYPT_COST", 10),
		BulkImportWorkers: getInt("BULK_IMPORT_WORKERS", 5),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

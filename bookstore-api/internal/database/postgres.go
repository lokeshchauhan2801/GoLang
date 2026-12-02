package database

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect opens a GORM connection to PostgreSQL. Connection settings come
// from DB_HOST, DB_PORT, DB_USER, DB_PASSWORD and DB_NAME, with defaults that
// match the Docker container from the lesson.
func Connect() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getenv("DB_HOST", "localhost"),
		getenv("DB_PORT", "5432"),
		getenv("DB_USER", "bookstore"),
		getenv("DB_PASSWORD", "bookstore"),
		getenv("DB_NAME", "bookstore"),
	)
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

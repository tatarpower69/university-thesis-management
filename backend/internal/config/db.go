package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() *gorm.DB {
	host := getEnv("DB_HOST", "localhost")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "password123")
	dbname := getEnv("DB_NAME", "thesis_db")
	port := getEnv("DB_PORT", "5432")
	sslmode := getEnv("DB_SSLMODE", "disable")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Almaty",
		host, user, password, dbname, port, sslmode)

	var database *gorm.DB
	var err error

	// Retry database connection as PostgreSQL container might start up slower
	for i := 1; i <= 10; i++ {
		log.Printf("Connecting to database (attempt %d/10)...", i)
		database, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err == nil {
			break
		}
		log.Printf("Database connection failed: %v. Retrying in 3 seconds...", err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to connect to database after 10 attempts: %v", err)
	}

	log.Println("Database connection established.")

	// The schema is already created via init.sql in the Docker entrypoint.
	// We only verify connectivity and do NOT run AutoMigrate to avoid
	// conflicts with pre-existing constraints from init.sql.
	var count int64
	if err := database.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema='public'").Scan(&count).Error; err != nil {
		log.Fatalf("Schema verification failed: %v", err)
	}
	log.Printf("Database schema ready. Public tables found: %d", count)

	DB = database
	return DB
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

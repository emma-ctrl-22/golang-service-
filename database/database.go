package database

import (
	"fmt"
	"gridguard-api/models"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// ConnectDatabase initializes the database connection
func ConnectDatabase() {
	var err error

	// Build DSN from environment variables
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", ""),
		getEnv("DB_NAME", "gridguard"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_SSL_MODE", "disable"),
		getEnv("DB_TIMEZONE", "UTC"),
	)

	// Configure GORM logger
	logLevel := logger.Silent
	if getEnv("DB_DEBUG", "false") == "true" {
		logLevel = logger.Info
	}

	// Connect to database
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connection established")
}

func AutoMigrate() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Preferences{},
		&models.PushToken{},
		&models.Device{},
		&models.Location{},
		&models.DeviceUser{},
		&models.PowerEvent{},
		&models.DeviceStats{},
		&models.UserBadge{},
		&models.Notification{},
		&models.BadgesConfig{},
		&models.UserStreak{},
	)

	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migration completed")
}

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}

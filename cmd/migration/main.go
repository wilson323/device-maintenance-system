package main

import (
	"fmt"
	"os"
	"time"

	"github.com/sirupsen/logrus"

	"device-maintenance-server/internal/domain"
	"device-maintenance-server/internal/infrastructure/database"
	"device-maintenance-server/internal/pkg/logger"
)

func main() {
	// Initialize logger
	appLogger := logger.NewLogger(logger.Config{
		Level:  "info",
		Format: "text",
		Output: "stdout",
	})

	appLogger.Info("Starting database migration...")

	// Load configuration
	dbConfig := database.Config{
		Host:            getEnv("DB_HOST", "localhost"),
		Port:            getEnvInt("DB_PORT", 5432),
		User:            getEnv("DB_USER", "admin"),
		Password:        getEnv("DB_PASSWORD", "secret"),
		DBName:          getEnv("DB_NAME", "device_maintenance"),
		SSLMode:         "disable",
		MaxIdleConns:    5,
		MaxOpenConns:    20,
		ConnMaxLifetime: time.Hour,
	}

	// Connect to database
	dbInstance, err := database.NewDatabase(dbConfig)
	if err != nil {
		appLogger.WithError(err).Fatal("Failed to connect to database")
	}

	// Run migrations
	if err := dbInstance.AutoMigrate(
		&domain.User{},
		&domain.Device{},
		&domain.DeviceConnection{},
		&domain.Command{},
		&domain.AuditLog{},
		&domain.SystemLog{},
		&domain.Event{},
	); err != nil {
		appLogger.WithError(err).Fatal("Failed to migrate database")
	}

	appLogger.Info("Database migration completed successfully")

	// Create default admin user if it doesn't exist
	createDefaultAdminUser(dbInstance, appLogger)

	appLogger.Info("Migration process completed")
}

func createDefaultAdminUser(db *database.Database, logger *logrus.Logger) {
	var userCount int64
	if err := db.GetDB().Model(&domain.User{}).Count(&userCount).Error; err != nil {
		logger.WithError(err).Error("Failed to count users")
		return
	}

	if userCount == 0 {
		adminPassword := getEnv("DEFAULT_ADMIN_PASSWORD", "admin123")
		adminUser := &domain.User{
			Username:  "admin",
			Email:     "admin@example.com",
			Password:  adminPassword, // In production, this should be hashed
			FirstName: "System",
			LastName:  "Administrator",
			Role:      "admin",
			IsActive:  true,
		}

		if err := db.GetDB().Create(adminUser).Error; err != nil {
			logger.WithError(err).Error("Failed to create default admin user")
		} else {
			logger.Info("Default admin user created successfully")
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}
package db

import (
	"fmt"
	"os"
	"path/filepath"

	"admin-web-tpm/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB holds the database connection
var DB *gorm.DB

// Initialize creates a new database connection and runs migrations
func Initialize(dbPath string) error {
	// Ensure the directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Run migrations
	if err := DB.AutoMigrate(&models.User{}); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create default admin user if no users exist
	var count int64
	DB.Model(&models.User{}).Count(&count)
	if count == 0 {
		// Create default admin user (username: admin, password: admin123)
		admin := models.User{
			Username: "admin",
			Email:    "admin@example.com",
			Password: "$2a$10$kejblYb6YHqrx5l16hKieOY8oDOdDFx.UPEicQKmdiNcsa6oW9tXW", // admin123
			Role:     "admin",
			Active:   true,
		}
		if err := DB.Create(&admin).Error; err != nil {
			return fmt.Errorf("failed to create default admin user: %w", err)
		}
		fmt.Println("Created default admin user: username=admin, password=admin123")
	}

	return nil
}

// Close closes the database connection
func Close() error {
	if DB == nil {
		return nil
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

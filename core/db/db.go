package db

import (
	"log"

	"linux-desktop-app/core/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB initializes the SQLite database and performs auto-migration
func InitDB(dbPath string) {
	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to local database: %v", err)
	}

	// Auto-migrate our models
	err = DB.AutoMigrate(
		&models.SystemStatLog{},
		&models.FileAccessLog{},
		&models.Alert{},
	)
	if err != nil {
		log.Fatalf("failed to auto migrate database schemas: %v", err)
	}
	log.Println("Database successfully initialized.")
}

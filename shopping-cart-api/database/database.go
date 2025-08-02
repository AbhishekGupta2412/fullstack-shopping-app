package database

import (
	"log"
	"shopping-cart-api/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// Connect and migrate the database
func ConnectDatabase() {
	var err error
	DB, err = gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connection successful.")

	// Auto-migrate schemas
	err = DB.AutoMigrate(&models.User{}, &models.Item{}, &models.Cart{}, &models.Order{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migrated.")
}
package config

import (
	"log"

	"book_store/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=localhost user=postgres password=123456 dbname=book_store_db port=25432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Database connection error:", err)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Book{},
		&models.FavoriteBook{},
	)
	if err != nil {
		log.Fatal("Migration error:", err)
	}

	DB = db
	log.Println("Database connected successfully!")
}

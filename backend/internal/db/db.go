package db

import (
	"filevault/internal/model"
	"log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
    dsn := "host=postgres user=lavanya password=secret123 dbname=filevault port=5432 sslmode=disable"
    var err error
    DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }

    log.Println("Connected to PostgreSQL via GORM")

    // This creates the users table if it doesn't exist
    err = DB.AutoMigrate(&model.User{},&model.File{},&model.FileContent{})
    if err != nil {
        log.Fatalf("AutoMigrate failed: %v", err)
    }
}

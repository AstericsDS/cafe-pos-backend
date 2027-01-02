package database


import (
	"gorm.io/gorm"
	"gorm.io/driver/mysql"
	"cafe-pos-backend/models"
	"fmt"
	"log"
	"os"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Failed to connect to MariaDB: ", err)
	}

	db.AutoMigrate(
		&models.Menu{},
		&models.Order{},
		&models.OrderItem{},
		&models.User{},
	)

	DB = db

	fmt.Println("Successfully connected to MariaDB")
}
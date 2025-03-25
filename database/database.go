package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func DatabaseInit() {
	var err error

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Error in loading .env file.")
	}

	databaseUrl := os.Getenv("DATABASE_URL")
	dsn := databaseUrl
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Println("databaseUrl ========", databaseUrl)
		panic("Cannot connect to database")
	}
	fmt.Println("Connected to database")
}

package database

import (
	"golang-todo/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
)

var DB *gorm.DB

func Connect() {

	db, err := gorm.Open(postgres.Open(config.Conf.DatabaseURL), &gorm.Config{})

	if err != nil {
		log.Fatal("Error connecting to database")
	}

	log.Println("Connected to database")

	DB = db
}

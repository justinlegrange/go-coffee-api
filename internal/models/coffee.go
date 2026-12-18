package models

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log/slog"
)

type Order struct {
	ID           int    `json:"id" gorm:"primary_key"`
	Size         string `json:"size"`
	DrinkName    string `json:"drink_name"`
	CustomerName string `json:"customer_name"`
}

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=coffee-postgres port=5432 user=postgres password=exampleCoffeePassword dbname=coffee"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("Failed to connect to the database, quitting", "ERR", err)
		return
	}

	db.AutoMigrate(&Order{})
	DB = db
}

package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/aslamabdika18/gocatering/config"
	"github.com/aslamabdika18/gocatering/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: .env file not found, using environment variables")
	}

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	log.Printf("GoCatering running on :%s", cfg.Port)
}

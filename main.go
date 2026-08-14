package main

import (
	"fmt"
	"log"

	"github.com/aslamabdika18/gocatering/config"
	"github.com/aslamabdika18/gocatering/database"
)

func main() {
	cfg := config.Load()

	if cfg.Port == "" {
		log.Fatal("PORT is required")
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Printf("GoCatering is running on port %s\n", cfg.Port)
	fmt.Println("Database connected successfully")
}

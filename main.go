package main

import (
	"fmt"
	"log"

	"github.com/aslamabdika18/gocatering/config"
)

func main() {
	cfg := config.Load()

	if cfg.Port == "" {
		log.Fatal("PORT is required")
	}

	fmt.Printf("GoCatering is running on port %s\n", cfg.Port)
}

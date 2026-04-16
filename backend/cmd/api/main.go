package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/northstarz/leadgen/internal/config"
	"github.com/northstarz/leadgen/internal/database"
	"github.com/northstarz/leadgen/internal/routes"
	"github.com/northstarz/leadgen/internal/seed"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file, using environment variables")
	}

	cfg := config.Load()
	db := database.Connect(cfg)
	database.Migrate(db)

	if os.Getenv("SEED_DB") == "true" {
		seed.Run(db)
	}

	router := routes.Setup(db, cfg)

	log.Printf("🚀 Northstarz LeadGen API running on :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server failed:", err)
	}
}

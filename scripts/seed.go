package main

import (
	"log"

	"github.com/yourname/fitspine-api/internal/config"
	"github.com/yourname/fitspine-api/internal/database"
	"github.com/yourname/fitspine-api/internal/seed"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to database
	database.Connect(cfg)

	// Run migrations
	database.Migrate()

	// Seed the database
	seed.SeedAll()

	log.Println("Database seeding completed successfully!")
}

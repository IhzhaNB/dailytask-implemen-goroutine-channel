package main

import (
	"log"
	"session-23/cmd"
	"session-23/internal/data/repository"
	"session-23/internal/wire"
	"session-23/pkg/database"
	"session-23/pkg/utils"
)

func main() {
	// 1. Load configuration from .env
	config, err := utils.ReadConfiguration()
	if err != nil {
		log.Fatal("Error reading configuration:", err)
	}

	// 2. Connect to database
	db, err := database.InitDB(config.DB)
	if err != nil {
		log.Fatal("Error connecting to database:", err)
	}
	defer db.Close()

	// 3. Create repository
	repo := repository.NewRepository(db)

	// 4. Setup routing with dependency injection
	router := wire.Wiring(repo)

	// 5. Start the server
	cmd.APIServer(router)
}

package main

import (
	"fmt"
	"log"
	"os"

	"./src/config"
	"./src/core"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize the server
	server, err := core.NewServer(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize server: %v", err)
	}

	fmt.Printf("Starting SoulForge Digital Twin Engine on port %s\n", cfg.Server.Port)
	
	// Start the server
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
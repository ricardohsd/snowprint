package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"snowprint/pkg/buffer"
	"snowprint/pkg/config"
	"snowprint/pkg/handlers"
	"snowprint/pkg/validator"
)

func main() {
	// Parse command line flags
	configFile := flag.String("config", "config.json", "path to configuration file")
	port := flag.String("port", "8080", "port to listen on")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Loaded configuration: buffer_size=%d, valid_path=%v, interval=%s",
		cfg.BufferSize, cfg.ValidPath, cfg.Interval)

	// Initialize components
	store := buffer.NewStore(cfg.BufferSize)
	v := validator.New(cfg, store)
	server := handlers.NewServer(v, store)

	// Setup routes
	mux := server.SetupRoutes()

	// Start server
	addr := fmt.Sprintf(":%s", *port)
	log.Printf("Starting Snowprint server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

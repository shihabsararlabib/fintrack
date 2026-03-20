package main

import (
	"log"
	"net/http"
	"path/filepath"

	"fintrack/internal/api"
	"fintrack/internal/config"
	"fintrack/internal/db"
)

func main() {
	cfg := config.Load()

	// Database
	database, err := db.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	// Router
	mux := http.NewServeMux()

	// API routes
	srv := api.NewServer(database)
	srv.RegisterRoutes(mux)

	// Static files — serve the frontend
	staticDir := filepath.Join(".", "static")
	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/", fs)

	// Start server
	log.Printf("🚀 FinTrack running at http://localhost%s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, api.Middleware(mux)); err != nil {
		log.Fatal(err)
	}
}

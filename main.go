package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"fintrack/internal/api"
	"fintrack/internal/db"
)

func main() {
	// Database
	dbPath := os.Getenv("FINTRACK_DB")
	if dbPath == "" {
		dbPath = "fintrack.db"
	}
	database, err := db.New(dbPath)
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
	addr := os.Getenv("FINTRACK_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("🚀 FinTrack running at http://localhost%s", addr)
	if err := http.ListenAndServe(addr, api.Middleware(mux)); err != nil {
		log.Fatal(err)
	}
}

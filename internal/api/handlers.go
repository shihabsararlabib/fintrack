package api

import (
	"encoding/json"
	"net/http"
	"time"

	"fintrack/internal/db"
)

// Server holds dependencies for HTTP handlers.
type Server struct {
	db *db.DB
}

// NewServer creates a new API server.
func NewServer(database *db.DB) *Server {
	return &Server{db: database}
}

// RegisterRoutes wires up all API endpoints.
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/transactions", s.handleTransactions)
	mux.HandleFunc("/api/transactions/", s.handleTransactionByID)
	mux.HandleFunc("/api/categories", s.handleCategories)
	mux.HandleFunc("/api/analytics/summary", s.handleSummary)
	mux.HandleFunc("/api/analytics/by-category", s.handleCategoryBreakdown)
	mux.HandleFunc("/api/analytics/trend", s.handleTrend)
	mux.HandleFunc("/api/budgets", s.handleBudgets)
	mux.HandleFunc("/api/import/csv", s.handleCSVImport)
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func currentMonth() string {
	return time.Now().Format("2006-01")
}

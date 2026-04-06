package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"fintrack/internal/config"
	"fintrack/internal/db"
)

type contextKey string

const userIDKey contextKey = "userID"

// Server holds dependencies for HTTP handlers.
type Server struct {
	db  *db.DB
	cfg config.Config
}

// NewServer creates a new API server.
func NewServer(database *db.DB, cfg config.Config) *Server {
	return &Server{db: database, cfg: cfg}
}

// RegisterRoutes wires up all API endpoints.
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	// Auth routes (public)
	mux.HandleFunc("/api/auth/register", s.handleRegister)
	mux.HandleFunc("/api/auth/login", s.handleLogin)
	mux.HandleFunc("/api/auth/logout", s.handleLogout)
	mux.HandleFunc("/api/auth/me", s.handleMe)
	mux.HandleFunc("/api/auth/google/login", s.handleGoogleLogin)
	mux.HandleFunc("/api/auth/google/callback", s.handleGoogleCallback)

	// Protected API routes
	mux.HandleFunc("/api/transactions", s.requireAuth(s.handleTransactions))
	mux.HandleFunc("/api/transactions/", s.requireAuth(s.handleTransactionByID))
	mux.HandleFunc("/api/categories", s.requireAuth(s.handleCategories))
	mux.HandleFunc("/api/analytics/summary", s.requireAuth(s.handleSummary))
	mux.HandleFunc("/api/analytics/by-category", s.requireAuth(s.handleCategoryBreakdown))
	mux.HandleFunc("/api/analytics/trend", s.requireAuth(s.handleTrend))
	mux.HandleFunc("/api/budgets", s.requireAuth(s.handleBudgets))
	mux.HandleFunc("/api/import/csv", s.requireAuth(s.handleCSVImport))
}

// requireAuth wraps a handler to check for a valid session cookie.
// It injects the authenticated user ID into the request context.
func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			writeError(w, 401, "not authenticated")
			return
		}
		session, err := s.db.GetSession(cookie.Value)
		if err != nil {
			writeError(w, 401, "session expired")
			return
		}
		// Inject user ID into context for downstream handlers
		ctx := context.WithValue(r.Context(), userIDKey, session.UserID)
		next(w, r.WithContext(ctx))
	}
}

// userIDFromContext extracts the authenticated user ID from the request context.
func userIDFromContext(r *http.Request) int64 {
	v, _ := r.Context().Value(userIDKey).(int64)
	return v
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

// isAuthenticated checks if a request has a valid session (used for page-level redirects).
func (s *Server) isAuthenticated(r *http.Request) bool {
	cookie, err := r.Cookie("session")
	if err != nil {
		return false
	}
	_, err = s.db.GetSession(cookie.Value)
	return err == nil
}

// ServeProtectedPage serves an HTML file only if authenticated, otherwise redirects to login.
func (s *Server) ServeProtectedPage(filePath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.isAuthenticated(r) {
			http.Redirect(w, r, "/login.html", http.StatusTemporaryRedirect)
			return
		}
		// Prevent caching of protected pages
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filePath)
	}
}

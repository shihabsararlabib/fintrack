package api

import (
	"net/http"

	"fintrack/internal/models"
)

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}
	userID := userIDFromContext(r)
	month := r.URL.Query().Get("month")
	if month == "" {
		month = currentMonth()
	}
	summary, err := s.db.GetSummary(userID, month)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, summary)
}

func (s *Server) handleCategoryBreakdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}
	userID := userIDFromContext(r)
	month := r.URL.Query().Get("month")
	if month == "" {
		month = currentMonth()
	}
	data, err := s.db.GetCategoryBreakdown(userID, month)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	if data == nil {
		data = []models.CategoryBreakdown{}
	}
	writeJSON(w, 200, data)
}

func (s *Server) handleTrend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}
	userID := userIDFromContext(r)
	month := r.URL.Query().Get("month")
	if month == "" {
		month = currentMonth()
	}
	data, err := s.db.GetMonthlyTrend(userID, month)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	if data == nil {
		data = []models.MonthlyTrend{}
	}
	writeJSON(w, 200, data)
}

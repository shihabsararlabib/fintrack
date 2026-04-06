package api

import (
	"encoding/json"
	"net/http"

	"fintrack/internal/models"
)

func (s *Server) handleBudgets(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r)

	switch r.Method {
	case http.MethodGet:
		month := r.URL.Query().Get("month")
		if month == "" {
			month = currentMonth()
		}
		budgets, err := s.db.GetBudgets(userID, month)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if budgets == nil {
			budgets = []models.Budget{}
		}
		writeJSON(w, 200, budgets)

	case http.MethodPost:
		var b models.Budget
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			writeError(w, 400, "invalid JSON: "+err.Error())
			return
		}
		if b.MonthlyLimit <= 0 {
			writeError(w, 400, "monthly_limit must be positive")
			return
		}
		if b.Month == "" {
			b.Month = currentMonth()
		}
		if err := s.db.UpsertBudget(userID, &b); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, b)

	default:
		writeError(w, 405, "method not allowed")
	}
}

package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fintrack/internal/models"
)

func (s *Server) handleTransactions(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r)

	switch r.Method {
	case http.MethodGet:
		month := r.URL.Query().Get("month")
		if month == "" {
			month = currentMonth()
		}
		txns, err := s.db.GetTransactions(userID, month)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if txns == nil {
			txns = []models.Transaction{}
		}
		writeJSON(w, 200, txns)

	case http.MethodPost:
		var t models.Transaction
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, 400, "invalid JSON: "+err.Error())
			return
		}
		if t.Amount <= 0 {
			writeError(w, 400, "amount must be positive")
			return
		}
		if t.Type != "income" && t.Type != "expense" {
			writeError(w, 400, "type must be 'income' or 'expense'")
			return
		}
		if t.Date == "" {
			t.Date = time.Now().Format("2006-01-02")
		}
		if err := s.db.CreateTransaction(userID, &t); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, t)

	default:
		writeError(w, 405, "method not allowed")
	}
}

func (s *Server) handleTransactionByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, 405, "method not allowed")
		return
	}
	userID := userIDFromContext(r)
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/transactions/"), "/")
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	if err := s.db.DeleteTransaction(userID, id); err != nil {
		writeError(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "deleted"})
}

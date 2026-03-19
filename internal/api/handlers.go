package api

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fintrack/internal/db"
	"fintrack/internal/models"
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
// helpers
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

// ---------------------------------------------------------------------------
// Transactions
// ---------------------------------------------------------------------------

func (s *Server) handleTransactions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		month := r.URL.Query().Get("month")
		if month == "" {
			month = currentMonth()
		}
		txns, err := s.db.GetTransactions(month)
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
		if err := s.db.CreateTransaction(&t); err != nil {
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
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/transactions/"), "/")
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	if err := s.db.DeleteTransaction(id); err != nil {
		writeError(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "deleted"})
}

// ---------------------------------------------------------------------------
// Categories
// ---------------------------------------------------------------------------

func (s *Server) handleCategories(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}
	cats, err := s.db.GetCategories()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, cats)
}

// ---------------------------------------------------------------------------
// Analytics
// ---------------------------------------------------------------------------

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}
	month := r.URL.Query().Get("month")
	if month == "" {
		month = currentMonth()
	}
	summary, err := s.db.GetSummary(month)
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
	month := r.URL.Query().Get("month")
	if month == "" {
		month = currentMonth()
	}
	data, err := s.db.GetCategoryBreakdown(month)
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
	month := r.URL.Query().Get("month")
	if month == "" {
		month = currentMonth()
	}
	data, err := s.db.GetMonthlyTrend(month)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	if data == nil {
		data = []models.MonthlyTrend{}
	}
	writeJSON(w, 200, data)
}

// ---------------------------------------------------------------------------
// Budgets
// ---------------------------------------------------------------------------

func (s *Server) handleBudgets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		month := r.URL.Query().Get("month")
		if month == "" {
			month = currentMonth()
		}
		budgets, err := s.db.GetBudgets(month)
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
		if err := s.db.UpsertBudget(&b); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, b)

	default:
		writeError(w, 405, "method not allowed")
	}
}

// ---------------------------------------------------------------------------
// CSV Import
// ---------------------------------------------------------------------------

func (s *Server) handleCSVImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}

	// Limit upload size to 10MB
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, 400, "missing file field: "+err.Error())
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// Read header
	header, err := reader.Read()
	if err != nil {
		writeError(w, 400, "cannot read CSV header: "+err.Error())
		return
	}

	// Build column index map (case-insensitive)
	colIdx := make(map[string]int)
	for i, h := range header {
		colIdx[strings.ToLower(strings.TrimSpace(h))] = i
	}

	// We expect: date, amount, type, category, description
	requiredCols := []string{"date", "amount", "type"}
	for _, col := range requiredCols {
		if _, ok := colIdx[col]; !ok {
			writeError(w, 400, fmt.Sprintf("missing required column: %s", col))
			return
		}
	}

	// Get categories for name→id mapping
	cats, _ := s.db.GetCategories()
	catMap := make(map[string]int64)
	for _, c := range cats {
		catMap[strings.ToLower(c.Name)] = c.ID
	}

	var txns []models.Transaction
	lineNum := 1
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("csv line %d: %v", lineNum, err)
			lineNum++
			continue
		}

		amount, err := strconv.ParseFloat(strings.TrimSpace(record[colIdx["amount"]]), 64)
		if err != nil || amount <= 0 {
			lineNum++
			continue
		}

		txnType := strings.ToLower(strings.TrimSpace(record[colIdx["type"]]))
		if txnType != "income" && txnType != "expense" {
			lineNum++
			continue
		}

		date := strings.TrimSpace(record[colIdx["date"]])

		var catID int64 = 8 // "Other Expense" default
		if idx, ok := colIdx["category"]; ok && idx < len(record) {
			catName := strings.ToLower(strings.TrimSpace(record[idx]))
			if id, found := catMap[catName]; found {
				catID = id
			}
		}
		if txnType == "income" && catID == 8 {
			catID = 12 // "Other Income" default
		}

		desc := ""
		if idx, ok := colIdx["description"]; ok && idx < len(record) {
			desc = strings.TrimSpace(record[idx])
		}

		txns = append(txns, models.Transaction{
			Amount:      amount,
			Type:        txnType,
			CategoryID:  catID,
			Description: desc,
			Date:        date,
		})
		lineNum++
	}

	if len(txns) == 0 {
		writeError(w, 400, "no valid transactions found in CSV")
		return
	}

	count, err := s.db.BulkCreateTransactions(txns)
	if err != nil {
		writeError(w, 500, "import failed: "+err.Error())
		return
	}

	writeJSON(w, 200, map[string]interface{}{
		"imported": count,
		"total":    len(txns),
	})
}

package api

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"fintrack/internal/models"
)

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

func (s *Server) handleCSVImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}

	userID := userIDFromContext(r)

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

	count, err := s.db.BulkCreateTransactions(userID, txns)
	if err != nil {
		writeError(w, 500, "import failed: "+err.Error())
		return
	}

	writeJSON(w, 200, map[string]interface{}{
		"imported": count,
		"total":    len(txns),
	})
}

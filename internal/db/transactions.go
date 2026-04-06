package db

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"fintrack/internal/models"
)

// ---------------------------------------------------------------------------
// Transactions
// ---------------------------------------------------------------------------

func (d *DB) CreateTransaction(userID int64, t *models.Transaction) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	t.ID = d.data.NextTxnID
	d.data.NextTxnID++
	t.UserID = userID
	t.CreatedAt = time.Now()
	t.Category = d.categoryName(t.CategoryID)
	d.data.Transactions = append(d.data.Transactions, *t)
	return d.flush()
}

func (d *DB) GetTransactions(userID int64, month string) ([]models.Transaction, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var out []models.Transaction
	for _, t := range d.data.Transactions {
		if t.UserID != userID {
			continue
		}
		if month != "" && !strings.HasPrefix(t.Date, month) {
			continue
		}
		out = append(out, t)
	}
	// Sort by date descending, then ID descending
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date > out[j].Date
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func (d *DB) DeleteTransaction(userID, id int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	for i, t := range d.data.Transactions {
		if t.ID == id && t.UserID == userID {
			d.data.Transactions = append(d.data.Transactions[:i], d.data.Transactions[i+1:]...)
			return d.flush()
		}
	}
	return fmt.Errorf("transaction %d not found", id)
}

func (d *DB) BulkCreateTransactions(userID int64, txns []models.Transaction) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	count := 0
	for _, t := range txns {
		t.ID = d.data.NextTxnID
		d.data.NextTxnID++
		t.UserID = userID
		t.CreatedAt = time.Now()
		t.Category = d.categoryName(t.CategoryID)
		d.data.Transactions = append(d.data.Transactions, t)
		count++
	}
	return count, d.flush()
}

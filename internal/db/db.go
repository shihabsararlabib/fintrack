package db

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"sync"

	"fintrack/internal/models"
)

// DB is a JSON-file-backed datastore. Zero external dependencies.
type DB struct {
	mu   sync.RWMutex
	path string
	data store
}

// storageUser is the DB-internal representation of a user that includes the
// password hash. The public models.User uses json:"-" for PasswordHash to
// prevent accidental API leakage.
type storageUser struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	GoogleID     string `json:"google_id,omitempty"`
	PasswordHash string `json:"password_hash"`
}

func toStorageUser(u models.User) storageUser {
	return storageUser{
		ID:           u.ID,
		Username:     u.Username,
		GoogleID:     u.GoogleID,
		PasswordHash: u.PasswordHash,
	}
}

func fromStorageUser(su storageUser) models.User {
	return models.User{
		ID:           su.ID,
		Username:     su.Username,
		GoogleID:     su.GoogleID,
		PasswordHash: su.PasswordHash,
	}
}

type store struct {
	Categories   []models.Category    `json:"categories"`
	Transactions []models.Transaction `json:"transactions"`
	Budgets      []models.Budget      `json:"budgets"`
	Users        []storageUser        `json:"users"`
	Sessions     []models.Session     `json:"sessions"`
	NextTxnID    int64                `json:"next_txn_id"`
	NextBudgetID int64                `json:"next_budget_id"`
	NextUserID   int64                `json:"next_user_id"`
}

// New opens (or creates) the JSON database file.
func New(path string) (*DB, error) {
	d := &DB{path: path}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		d.data = store{NextTxnID: 1, NextBudgetID: 1, NextUserID: 1}
		d.seed()
		return d, d.flush()
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read db: %w", err)
	}
	if err := json.Unmarshal(raw, &d.data); err != nil {
		return nil, fmt.Errorf("decode db: %w", err)
	}
	return d, nil
}

// Close is a no-op for the JSON backend but satisfies a clean shutdown pattern.
func (d *DB) Close() error { return nil }

func (d *DB) flush() error {
	raw, err := json.MarshalIndent(d.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(d.path, raw, 0644)
}

// ---------------------------------------------------------------------------
// Seed default categories
// ---------------------------------------------------------------------------

func (d *DB) seed() {
	d.data.Categories = []models.Category{
		{ID: 1, Name: "Food & Dining", Icon: "🍔", Color: "#e17055", Type: "expense"},
		{ID: 2, Name: "Transport", Icon: "🚗", Color: "#0984e3", Type: "expense"},
		{ID: 3, Name: "Entertainment", Icon: "🎬", Color: "#6c5ce7", Type: "expense"},
		{ID: 4, Name: "Bills & Utilities", Icon: "💡", Color: "#fdcb6e", Type: "expense"},
		{ID: 5, Name: "Shopping", Icon: "🛍️", Color: "#e84393", Type: "expense"},
		{ID: 6, Name: "Health", Icon: "💊", Color: "#00b894", Type: "expense"},
		{ID: 7, Name: "Education", Icon: "📚", Color: "#00cec9", Type: "expense"},
		{ID: 8, Name: "Other Expense", Icon: "📦", Color: "#636e72", Type: "expense"},
		{ID: 9, Name: "Salary", Icon: "💰", Color: "#00b894", Type: "income"},
		{ID: 10, Name: "Freelance", Icon: "💻", Color: "#0984e3", Type: "income"},
		{ID: 11, Name: "Investment", Icon: "📈", Color: "#6c5ce7", Type: "income"},
		{ID: 12, Name: "Other Income", Icon: "🎁", Color: "#fdcb6e", Type: "income"},
	}
}

// ---------------------------------------------------------------------------
// Categories
// ---------------------------------------------------------------------------

func (d *DB) GetCategories() ([]models.Category, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := make([]models.Category, len(d.data.Categories))
	copy(out, d.data.Categories)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Type != out[j].Type {
			return out[i].Type < out[j].Type
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// categoryName returns the category name for a given ID.
// IMPORTANT: Caller must hold d.mu (read or write lock).
func (d *DB) categoryName(id int64) string {
	for _, c := range d.data.Categories {
		if c.ID == id {
			return c.Name
		}
	}
	return "Unknown"
}

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

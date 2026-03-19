package db

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"fintrack/internal/models"
)

// DB is a JSON-file-backed datastore. Zero external dependencies.
type DB struct {
	mu   sync.RWMutex
	path string
	data store
}

type store struct {
	Categories   []models.Category   `json:"categories"`
	Transactions []models.Transaction `json:"transactions"`
	Budgets      []models.Budget     `json:"budgets"`
	NextTxnID    int64               `json:"next_txn_id"`
	NextBudgetID int64               `json:"next_budget_id"`
}

// New opens (or creates) the JSON database file.
func New(path string) (*DB, error) {
	d := &DB{path: path}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		d.data = store{NextTxnID: 1, NextBudgetID: 1}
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

func (d *DB) categoryName(id int64) string {
	for _, c := range d.data.Categories {
		if c.ID == id {
			return c.Name
		}
	}
	return "Unknown"
}

// ---------------------------------------------------------------------------
// Transactions
// ---------------------------------------------------------------------------

func (d *DB) CreateTransaction(t *models.Transaction) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	t.ID = d.data.NextTxnID
	d.data.NextTxnID++
	t.CreatedAt = time.Now()
	t.Category = d.categoryName(t.CategoryID)
	d.data.Transactions = append(d.data.Transactions, *t)
	return d.flush()
}

func (d *DB) GetTransactions(month string) ([]models.Transaction, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var out []models.Transaction
	for _, t := range d.data.Transactions {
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

func (d *DB) DeleteTransaction(id int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	for i, t := range d.data.Transactions {
		if t.ID == id {
			d.data.Transactions = append(d.data.Transactions[:i], d.data.Transactions[i+1:]...)
			return d.flush()
		}
	}
	return fmt.Errorf("transaction %d not found", id)
}

func (d *DB) BulkCreateTransactions(txns []models.Transaction) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	count := 0
	for _, t := range txns {
		t.ID = d.data.NextTxnID
		d.data.NextTxnID++
		t.CreatedAt = time.Now()
		t.Category = d.categoryName(t.CategoryID)
		d.data.Transactions = append(d.data.Transactions, t)
		count++
	}
	return count, d.flush()
}

// ---------------------------------------------------------------------------
// Budgets
// ---------------------------------------------------------------------------

func (d *DB) UpsertBudget(b *models.Budget) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Check for existing
	for i, existing := range d.data.Budgets {
		if existing.CategoryID == b.CategoryID && existing.Month == b.Month {
			d.data.Budgets[i].MonthlyLimit = b.MonthlyLimit
			b.ID = existing.ID
			return d.flush()
		}
	}

	b.ID = d.data.NextBudgetID
	d.data.NextBudgetID++
	b.Category = d.categoryName(b.CategoryID)
	d.data.Budgets = append(d.data.Budgets, *b)
	return d.flush()
}

func (d *DB) GetBudgets(month string) ([]models.Budget, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var out []models.Budget
	for _, b := range d.data.Budgets {
		if b.Month != month {
			continue
		}
		// Calculate spent
		var spent float64
		for _, t := range d.data.Transactions {
			if t.CategoryID == b.CategoryID && t.Type == "expense" && strings.HasPrefix(t.Date, month) {
				spent += t.Amount
			}
		}
		bc := b
		bc.Spent = spent
		bc.Category = d.categoryName(b.CategoryID)
		out = append(out, bc)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Category < out[j].Category })
	return out, nil
}

// ---------------------------------------------------------------------------
// Analytics
// ---------------------------------------------------------------------------

func (d *DB) GetSummary(month string) (*models.Summary, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	s := &models.Summary{}
	for _, t := range d.data.Transactions {
		if !strings.HasPrefix(t.Date, month) {
			continue
		}
		if t.Type == "income" {
			s.TotalIncome += t.Amount
		} else {
			s.TotalExpense += t.Amount
		}
	}
	s.NetBalance = s.TotalIncome - s.TotalExpense
	if s.TotalIncome > 0 {
		s.SavingsRate = (s.NetBalance / s.TotalIncome) * 100
	}
	return s, nil
}

func (d *DB) GetCategoryBreakdown(month string) ([]models.CategoryBreakdown, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	catTotals := make(map[int64]float64)
	var grandTotal float64

	for _, t := range d.data.Transactions {
		if t.Type != "expense" || !strings.HasPrefix(t.Date, month) {
			continue
		}
		catTotals[t.CategoryID] += t.Amount
		grandTotal += t.Amount
	}

	var items []models.CategoryBreakdown
	for catID, total := range catTotals {
		var cat models.Category
		for _, c := range d.data.Categories {
			if c.ID == catID {
				cat = c
				break
			}
		}
		pct := 0.0
		if grandTotal > 0 {
			pct = (total / grandTotal) * 100
		}
		items = append(items, models.CategoryBreakdown{
			CategoryID: catID,
			Category:   cat.Name,
			Color:      cat.Color,
			Icon:       cat.Icon,
			Total:      total,
			Percentage: pct,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Total > items[j].Total })
	return items, nil
}

func (d *DB) GetMonthlyTrend(currentMonth string) ([]models.MonthlyTrend, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// Generate last 6 months
	parts := strings.Split(currentMonth, "-")
	year := 0
	month := 0
	fmt.Sscanf(parts[0], "%d", &year)
	fmt.Sscanf(parts[1], "%d", &month)

	var months []string
	for i := 5; i >= 0; i-- {
		t := time.Date(year, time.Month(month)-time.Duration(i), 1, 0, 0, 0, 0, time.UTC)
		months = append(months, t.Format("2006-01"))
	}

	// Aggregate
	incomeByMonth := make(map[string]float64)
	expenseByMonth := make(map[string]float64)
	for _, t := range d.data.Transactions {
		ym := t.Date[:7] // YYYY-MM
		if t.Type == "income" {
			incomeByMonth[ym] += t.Amount
		} else {
			expenseByMonth[ym] += t.Amount
		}
	}

	var trends []models.MonthlyTrend
	for _, m := range months {
		trends = append(trends, models.MonthlyTrend{
			Month:   m,
			Income:  incomeByMonth[m],
			Expense: expenseByMonth[m],
		})
	}
	return trends, nil
}

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

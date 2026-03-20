package db

import (
	"sort"
	"strings"

	"fintrack/internal/models"
)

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

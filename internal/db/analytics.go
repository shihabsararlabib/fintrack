package db

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"fintrack/internal/models"
)

// ---------------------------------------------------------------------------
// Analytics
// ---------------------------------------------------------------------------

func (d *DB) GetSummary(userID int64, month string) (*models.Summary, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	s := &models.Summary{}
	for _, t := range d.data.Transactions {
		if t.UserID != userID || !strings.HasPrefix(t.Date, month) {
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

func (d *DB) GetCategoryBreakdown(userID int64, month string) ([]models.CategoryBreakdown, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	catTotals := make(map[int64]float64)
	var grandTotal float64

	for _, t := range d.data.Transactions {
		if t.UserID != userID || t.Type != "expense" || !strings.HasPrefix(t.Date, month) {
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

func (d *DB) GetMonthlyTrend(userID int64, currentMonth string) ([]models.MonthlyTrend, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// Validate month format
	if len(currentMonth) < 7 {
		return nil, fmt.Errorf("invalid month format: %q (expected YYYY-MM)", currentMonth)
	}

	// Generate last 6 months
	parts := strings.Split(currentMonth, "-")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid month format: %q (expected YYYY-MM)", currentMonth)
	}
	year := 0
	month := 0
	fmt.Sscanf(parts[0], "%d", &year)
	fmt.Sscanf(parts[1], "%d", &month)

	if year == 0 || month == 0 {
		return nil, fmt.Errorf("invalid month format: %q (expected YYYY-MM)", currentMonth)
	}

	var months []string
	for i := 5; i >= 0; i-- {
		t := time.Date(year, time.Month(month)-time.Month(i), 1, 0, 0, 0, 0, time.UTC)
		months = append(months, t.Format("2006-01"))
	}

	// Aggregate this user's data
	incomeByMonth := make(map[string]float64)
	expenseByMonth := make(map[string]float64)
	for _, t := range d.data.Transactions {
		if t.UserID != userID {
			continue
		}
		if len(t.Date) < 7 {
			continue // skip malformed dates
		}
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

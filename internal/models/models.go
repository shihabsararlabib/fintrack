package models

import "time"

// Transaction represents a financial transaction (income or expense).
type Transaction struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Amount      float64   `json:"amount"`
	Type        string    `json:"type"` // "income" or "expense"
	CategoryID  int64     `json:"category_id"`
	Category    string    `json:"category,omitempty"`
	Description string    `json:"description"`
	Date        string    `json:"date"` // YYYY-MM-DD
	CreatedAt   time.Time `json:"created_at"`
}

// Category represents a spending/income category.
type Category struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
	Type  string `json:"type"` // "income" or "expense" or "both"
}

// Budget represents a monthly budget for a category.
type Budget struct {
	ID           int64   `json:"id"`
	UserID       int64   `json:"user_id"`
	CategoryID   int64   `json:"category_id"`
	Category     string  `json:"category,omitempty"`
	MonthlyLimit float64 `json:"monthly_limit"`
	Spent        float64 `json:"spent,omitempty"`
	Month        string  `json:"month"` // YYYY-MM
}

// Summary holds high-level monthly analytics.
type Summary struct {
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	NetBalance   float64 `json:"net_balance"`
	SavingsRate  float64 `json:"savings_rate"` // percentage
}

// CategoryBreakdown represents spending in one category.
type CategoryBreakdown struct {
	CategoryID int64   `json:"category_id"`
	Category   string  `json:"category"`
	Color      string  `json:"color"`
	Icon       string  `json:"icon"`
	Total      float64 `json:"total"`
	Percentage float64 `json:"percentage"`
}

// MonthlyTrend represents income vs expense for one month.
type MonthlyTrend struct {
	Month   string  `json:"month"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

// User represents an application user.
type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	GoogleID     string `json:"google_id,omitempty"`
	PasswordHash string `json:"-"` // Never marshalled to API responses
}

// Session represents an active user session.
type Session struct {
	Token     string `json:"token"`
	UserID    int64  `json:"user_id"`
	CreatedAt string `json:"created_at"`
}

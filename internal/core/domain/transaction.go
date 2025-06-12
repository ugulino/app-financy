package domain

import "time"

// TransactionType represents the type of transaction (debit or credit)
type TransactionType string

const (
	Debit  TransactionType = "debit"
	Credit TransactionType = "credit"
)

// Transaction represents a financial transaction
type Transaction struct {
	ID          string          `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	AccountID   string          `json:"account_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Type        TransactionType `json:"type" example:"credit"`
	Amount      float64         `json:"amount" example:"100.50"`
	Timestamp   time.Time       `json:"timestamp" example:"2024-03-20T15:04:05Z"`
	Description string          `json:"description" example:"Salary deposit"`
}

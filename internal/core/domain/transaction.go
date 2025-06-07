package domain

import "time"

type TransactionType string

const (
	Debit  TransactionType = "debit"
	Credit TransactionType = "credit"
)

type Transaction struct {
	ID          string
	AccountID   string
	Type        TransactionType
	Amount      float64
	Timestamp   time.Time
	Description string
}

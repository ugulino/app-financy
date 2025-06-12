package domain

// Account represents a bank account
type Account struct {
	ID      string  `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name    string  `json:"name" example:"My Bank Account"`
	Balance float64 `json:"balance" example:"1000.50"`
}

package ports

import "financial-control/internal/core/domain"

type AccountRepository interface {
	Save(account domain.Account) error
	FindByID(id string) (domain.Account, error)
	Update(account domain.Account) error
	FindAll() ([]domain.Account, error)
}

type TransactionRepository interface {
	Save(transaction domain.Transaction) error
	FindByAccountID(accountID string) ([]domain.Transaction, error)
	FindAll() ([]domain.Transaction, error)
}

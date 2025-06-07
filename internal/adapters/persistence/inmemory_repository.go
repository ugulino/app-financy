package persistence

import (
	"errors"
	"financial-control/internal/core/domain"
	"sync"
)

var ErrAccountNotFound = errors.New("account not found")
// It's good practice to also have an error for when an account already exists if Save is strictly for creation
var ErrAccountAlreadyExists = errors.New("account already exists")
var ErrTransactionNotFound = errors.New("transaction not found") // Though not explicitly used by current methods, good for completeness

type InMemoryRepository struct {
	accounts        map[string]domain.Account
	transactions    map[string][]domain.Transaction // Keyed by AccountID
	allTransactions []domain.Transaction          // For GetConsolidatedStatement
	mu              sync.RWMutex
}

// NewInMemoryRepository creates a new in-memory repository
func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		accounts:        make(map[string]domain.Account),
		transactions:    make(map[string][]domain.Transaction),
		allTransactions: make([]domain.Transaction, 0),
	}
}

// --- AccountRepository Implementation ---

func (r *InMemoryRepository) Save(account domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.accounts[account.ID]; exists {
		return ErrAccountAlreadyExists // Or handle as an update, but API implies Save is for new
	}
	r.accounts[account.ID] = account
	return nil
}

func (r *InMemoryRepository) FindByID(id string) (domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	account, exists := r.accounts[id]
	if !exists {
		return domain.Account{}, ErrAccountNotFound
	}
	return account, nil
}

func (r *InMemoryRepository) Update(account domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.accounts[account.ID]; !exists {
		return ErrAccountNotFound
	}
	r.accounts[account.ID] = account
	return nil
}

func (r *InMemoryRepository) FindAll() ([]domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	accountsList := make([]domain.Account, 0, len(r.accounts))
	for _, acc := range r.accounts {
		accountsList = append(accountsList, acc)
	}
	return accountsList, nil
}

// --- TransactionRepository Implementation ---

func (r *InMemoryRepository) Save(transaction domain.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Ensure the account exists before saving a transaction for it
	// This is a data integrity check, though the service layer should ideally prevent this.
	if _, accExists := r.accounts[transaction.AccountID]; !accExists {
		return ErrAccountNotFound // Cannot save transaction for non-existent account
	}

	r.transactions[transaction.AccountID] = append(r.transactions[transaction.AccountID], transaction)
	r.allTransactions = append(r.allTransactions, transaction)
	return nil
}

func (r *InMemoryRepository) FindByAccountID(accountID string) ([]domain.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// It's important to check if the account itself exists, not just if there are transactions.
	// The service layer's GetAccountStatement already checks if the account exists,
	// so this check here is more for the integrity of the TransactionRepository itself.
	if _, accExists := r.accounts[accountID]; !accExists {
		// Depending on desired behavior, could return ErrAccountNotFound or just an empty slice.
		// Returning empty slice if account exists but has no transactions is fine.
		// If account *doesn't* exist, an error might be more appropriate or let service handle.
		// For now, align with service expectation: if account exists, return its transactions (even if empty).
		// If GetAccountStatement in service already checks account, this specific check here might be redundant
		// for that call path, but good for direct repo users.
		// However, the current AccountService.GetAccountStatement checks account existence first.
		// So, we can assume accountID is valid if called from there.
	}


	txs, exists := r.transactions[accountID]
	if !exists {
		return []domain.Transaction{}, nil // No transactions for this account, return empty slice
	}

	// Return a copy to prevent modification of the internal slice
	txsCopy := make([]domain.Transaction, len(txs))
	copy(txsCopy, txs)
	return txsCopy, nil
}

func (r *InMemoryRepository) FindAll() ([]domain.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a copy to prevent modification of the internal slice
	allTxsCopy := make([]domain.Transaction, len(r.allTransactions))
	copy(allTxsCopy, r.allTransactions)
	return allTxsCopy, nil
}

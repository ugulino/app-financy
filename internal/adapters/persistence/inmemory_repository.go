package persistence

import (
	"errors"
	"financial-control/internal/core/domain" // Already imported, ensure it's used for domain errors
	"sync"
)

// ErrAccountAlreadyExists is specific to this repository's Save logic.
var ErrAccountAlreadyExists = errors.New("account already exists")

// ErrTransactionNotFound is defined but not explicitly used by current methods, good for completeness.
// Consider moving to domain errors if it becomes generally applicable.
var ErrTransactionNotFound = errors.New("transaction not found")

// InMemoryAccountRepository implements ports.AccountRepository
type InMemoryAccountRepository struct {
	accounts map[string]domain.Account
	mu       sync.RWMutex
}

// NewInMemoryAccountRepository creates a new in-memory account repository
func NewInMemoryAccountRepository() *InMemoryAccountRepository {
	return &InMemoryAccountRepository{
		accounts: make(map[string]domain.Account),
	}
}

func (r *InMemoryAccountRepository) Save(account domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.accounts[account.ID]; exists {
		return ErrAccountAlreadyExists
	}
	r.accounts[account.ID] = account
	return nil
}

func (r *InMemoryAccountRepository) FindByID(id string) (domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	account, exists := r.accounts[id]
	if !exists {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	return account, nil
}

func (r *InMemoryAccountRepository) Update(account domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.accounts[account.ID]; !exists {
		return domain.ErrAccountNotFound
	}
	r.accounts[account.ID] = account
	return nil
}

func (r *InMemoryAccountRepository) FindAll() ([]domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	accountsList := make([]domain.Account, 0, len(r.accounts))
	for _, acc := range r.accounts {
		accountsList = append(accountsList, acc)
	}
	return accountsList, nil
}

// InMemoryTransactionRepository implements ports.TransactionRepository
type InMemoryTransactionRepository struct {
	transactions    map[string][]domain.Transaction // Keyed by AccountID
	allTransactions []domain.Transaction          // For GetConsolidatedStatement
	mu              sync.RWMutex
	// Reference to account repository for integrity checks, or pass through methods
	accountRepo *InMemoryAccountRepository // Needed to check if account exists
}

// NewInMemoryTransactionRepository creates a new in-memory transaction repository
func NewInMemoryTransactionRepository(accountRepo *InMemoryAccountRepository) *InMemoryTransactionRepository {
	return &InMemoryTransactionRepository{
		transactions:    make(map[string][]domain.Transaction),
		allTransactions: make([]domain.Transaction, 0),
		accountRepo:     accountRepo,
	}
}

func (r *InMemoryTransactionRepository) Save(transaction domain.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Ensure the account exists before saving a transaction for it
	// This is a data integrity check, though the service layer should ideally prevent this.
	if _, err := r.accountRepo.FindByID(transaction.AccountID); err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) { // Use errors.Is for checking wrapped errors if applicable, or direct comparison for sentinel errors.
			return domain.ErrAccountNotFound
		}
		return err // Propagate other errors, could be wrapped further up if needed
	}

	r.transactions[transaction.AccountID] = append(r.transactions[transaction.AccountID], transaction)
	r.allTransactions = append(r.allTransactions, transaction)
	return nil
}

func (r *InMemoryTransactionRepository) FindByAccountID(accountID string) ([]domain.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// It's important to check if the account itself exists, not just if there are transactions.
	if _, err := r.accountRepo.FindByID(accountID); err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) { // Use errors.Is for checking wrapped errors if applicable, or direct comparison.
			// If the account doesn't exist, we should probably return an error,
			// or at least be consistent with the service layer's expectations.
			// Given that AccountService.GetAccountStatement checks for account existence,
			// if this is called directly, it should probably return domain.ErrAccountNotFound.
			return nil, domain.ErrAccountNotFound
		}
		return nil, err // Propagate other errors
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

func (r *InMemoryTransactionRepository) FindAll() ([]domain.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a copy to prevent modification of the internal slice
	allTxsCopy := make([]domain.Transaction, len(r.allTransactions))
	copy(allTxsCopy, r.allTransactions)
	return allTxsCopy, nil
}

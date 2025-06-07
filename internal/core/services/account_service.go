package services

import (
	"errors"
	"financial-control/internal/core/domain"
	"financial-control/internal/core/ports"
	"time"

	"github.com/google/uuid"
)

type AccountServiceImpl struct {
	accountRepo     ports.AccountRepository
	transactionRepo ports.TransactionRepository
}

func NewAccountService(accountRepo ports.AccountRepository, transactionRepo ports.TransactionRepository) *AccountServiceImpl {
	return &AccountServiceImpl{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *AccountServiceImpl) CreateAccount(name string) (domain.Account, error) {
	if name == "" {
		return domain.Account{}, errors.New("account name cannot be empty")
	}

	account := domain.Account{
		ID:      uuid.NewString(),
		Name:    name,
		Balance: 0,
	}

	err := s.accountRepo.Save(account)
	if err != nil {
		return domain.Account{}, err
	}
	return account, nil
}

func (s *AccountServiceImpl) PostTransaction(accountID string, transactionType domain.TransactionType, amount float64, description string) (domain.Transaction, error) {
	if amount <= 0 {
		return domain.Transaction{}, errors.New("transaction amount must be positive")
	}

	account, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		return domain.Transaction{}, errors.New("account not found")
	}

	switch transactionType {
	case domain.Debit:
		if account.Balance < amount {
			return domain.Transaction{}, errors.New("insufficient funds")
		}
		account.Balance -= amount
	case domain.Credit:
		account.Balance += amount
	default:
		return domain.Transaction{}, errors.New("invalid transaction type")
	}

	transaction := domain.Transaction{
		ID:          uuid.NewString(),
		AccountID:   accountID,
		Type:        transactionType,
		Amount:      amount,
		Timestamp:   time.Now(),
		Description: description,
	}

	err = s.transactionRepo.Save(transaction)
	if err != nil {
		return domain.Transaction{}, err
	}

	err = s.accountRepo.Update(account)
	if err != nil {
		// Attempt to "rollback" transaction save - best effort for now
		// In a real system, this would be part of a larger transaction management strategy
		// For example, by deleting the saved transaction.
		// For now, we'll just return the error.
		return domain.Transaction{}, errors.New("failed to update account after posting transaction: " + err.Error())
	}

	return transaction, nil
}

func (s *AccountServiceImpl) TransferFunds(fromAccountID string, toAccountID string, amount float64, description string) error {
	if amount <= 0 {
		return errors.New("transfer amount must be positive")
	}
	if fromAccountID == toAccountID {
		return errors.New("source and destination accounts cannot be the same")
	}

	fromAccount, err := s.accountRepo.FindByID(fromAccountID)
	if err != nil {
		return errors.New("source account not found")
	}

	toAccount, err := s.accountRepo.FindByID(toAccountID)
	if err != nil {
		return errors.New("destination account not found")
	}

	if fromAccount.Balance < amount {
		return errors.New("insufficient funds in source account")
	}

	// Store original balances for potential rollback
	originalFromAccount := fromAccount
	originalToAccount := toAccount

	// 1. Create transaction objects first (without saving yet)
	debitTransaction := domain.Transaction{
		ID:          uuid.NewString(),
		AccountID:   fromAccountID,
		Type:        domain.Debit,
		Amount:      amount,
		Timestamp:   time.Now(), // Capture consistent timestamp for both legs
		Description: description,
	}
	creditTransaction := domain.Transaction{
		ID:          uuid.NewString(),
		AccountID:   toAccountID,
		Type:        domain.Credit,
		Amount:      amount,
		Timestamp:   debitTransaction.Timestamp, // Use same timestamp
		Description: description,
	}

	// 2. Update FromAccount
	fromAccount.Balance -= amount
	err = s.accountRepo.Update(fromAccount)
	if err != nil {
		// Failure here means no changes were persisted yet.
		return errors.New("failed to update source account: " + err.Error())
	}

	// 3. Update ToAccount
	toAccount.Balance += amount
	err = s.accountRepo.Update(toAccount)
	if err != nil {
		// Attempt to revert FromAccount update
		// This is a best-effort rollback. If this also fails, the system might be inconsistent.
		// A proper transaction manager or Unit of Work pattern would handle this more robustly.
		// log.Printf("CRITICAL: Failed to update destination account for transfer %s to %s. Attempting to revert source account %s.", fromAccountID, toAccountID, fromAccountID)
		revertErr := s.accountRepo.Update(originalFromAccount)
		if revertErr != nil {
			// log.Printf("CRITICAL: FAILED TO REVERT source account %s after failed destination update. Inconsistent state. Error: %v", fromAccountID, revertErr)
			// At this point, fromAccount is debited, but toAccount is not credited. This is bad.
		}
		return errors.New("failed to update destination account: " + err.Error() + " (source account revert attempt made)")
	}

	// 4. Save Debit Transaction
	err = s.transactionRepo.Save(debitTransaction)
	if err != nil {
		// Attempt to revert both account updates
		// log.Printf("CRITICAL: Failed to save debit transaction for transfer %s to %s. Attempting to revert accounts.", fromAccountID, toAccountID)
		revertFromErr := s.accountRepo.Update(originalFromAccount)
		revertToErr := s.accountRepo.Update(originalToAccount)
		if revertFromErr != nil || revertToErr != nil {
			// log.Printf("CRITICAL: FAILED TO REVERT accounts after failed debit transaction save. Inconsistent state. FromErr: %v, ToErr: %v", revertFromErr, revertToErr)
		}
		return errors.New("failed to save debit transaction: " + err.Error() + " (account revert attempt made)")
	}

	// 5. Save Credit Transaction
	err = s.transactionRepo.Save(creditTransaction)
	if err != nil {
		// Attempt to revert both account updates and the debit transaction.
		// Deleting the debit transaction is not supported by the current repository interface.
		// This highlights a limitation of the current best-effort rollback strategy.
		// log.Printf("CRITICAL: Failed to save credit transaction for transfer %s to %s. Attempting to revert accounts and debit tx (latter not possible).", fromAccountID, toAccountID)
		revertFromErr := s.accountRepo.Update(originalFromAccount)
		revertToErr := s.accountRepo.Update(originalToAccount)
		// Ideally, also: s.transactionRepo.Delete(debitTransaction.ID)

		if revertFromErr != nil || revertToErr != nil {
			// log.Printf("CRITICAL: FAILED TO REVERT accounts after failed credit transaction save. Inconsistent state. FromErr: %v, ToErr: %v", revertFromErr, revertToErr)
		}
		return errors.New("failed to save credit transaction: " + err.Error() + " (account revert attempt made; debit transaction may be orphaned)")
	}

	return nil
}

func (s *AccountServiceImpl) GetAccountStatement(accountID string) ([]domain.Transaction, error) {
	_, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		return nil, errors.New("account not found")
	}
	return s.transactionRepo.FindByAccountID(accountID)
}

func (s *AccountServiceImpl) GetConsolidatedStatement() ([]domain.Transaction, error) {
	return s.transactionRepo.FindAll()
}

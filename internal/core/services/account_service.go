package services

import (
	"errors"
	"financial-control/internal/core/domain"
	"financial-control/internal/core/ports"
	"fmt"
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
		return domain.Account{}, domain.ErrInvalidInputParameter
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
		return domain.Transaction{}, domain.ErrAmountMustBePositive
	}

	account, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		// Assuming FindByID returns an error that can be checked with errors.Is(err, domain.ErrAccountNotFound)
		// or it directly returns domain.ErrAccountNotFound from the repo port adaptation layer.
		// For now, we'll check if the error is specifically domain.ErrAccountNotFound.
		// If the repository returns its own error type, the handler or a middleware should translate it.
		if errors.Is(err, domain.ErrAccountNotFound) {
			return domain.Transaction{}, domain.ErrAccountNotFound
		}
		// For other unexpected errors from FindByID
		return domain.Transaction{}, fmt.Errorf("failed to find account: %w", err)
	}

	switch transactionType {
	case domain.Debit:
		if account.Balance < amount {
			return domain.Transaction{}, domain.ErrInsufficientFunds
		}
		account.Balance -= amount
	case domain.Credit:
		account.Balance += amount
	default:
		return domain.Transaction{}, domain.ErrInvalidInputParameter // Or a new domain.ErrInvalidTransactionType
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
		return domain.Transaction{}, fmt.Errorf("%w: %v", domain.ErrTransactionSaveFailed, err)
	}

	err = s.accountRepo.Update(account)
	if err != nil {
		// Attempt to "rollback" transaction save - best effort for now
		// In a real system, this would be part of a larger transaction management strategy
		// For example, by deleting the saved transaction.
		// For now, we'll just return the error.
		// Consider a more specific error or UoW for rollback.
		return domain.Transaction{}, fmt.Errorf("%w: %v", domain.ErrAccountUpdateFailed, err)
	}

	return transaction, nil
}

func (s *AccountServiceImpl) TransferFunds(fromAccountID string, toAccountID string, amount float64, description string) error {
	if amount <= 0 {
		return domain.ErrAmountMustBePositive
	}
	if fromAccountID == toAccountID {
		return domain.ErrSameAccountTransfer
	}

	fromAccount, err := s.accountRepo.FindByID(fromAccountID)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			return fmt.Errorf("%w: source account %s not found", domain.ErrAccountNotFound, fromAccountID)
		}
		return fmt.Errorf("%w: failed to find source account: %v", domain.ErrTransferFailed, err)
	}

	toAccount, err := s.accountRepo.FindByID(toAccountID)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			return fmt.Errorf("%w: destination account %s not found", domain.ErrAccountNotFound, toAccountID)
		}
		return fmt.Errorf("%w: failed to find destination account: %v", domain.ErrTransferFailed, err)
	}

	if fromAccount.Balance < amount {
		return domain.ErrInsufficientFunds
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
		return fmt.Errorf("%w: failed to update source account: %v", domain.ErrTransferFailed, err)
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
			// The original error (err) is more important to return, but we are in a bad state.
			return fmt.Errorf("%w: failed to update destination account (%v) and failed to revert source account (%v)", domain.ErrTransferFailed, err, revertErr)
		}
		return fmt.Errorf("%w: failed to update destination account: %v (source account revert attempt made)", domain.ErrTransferFailed, err)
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
		// The original error (err) is more important to return.
		return fmt.Errorf("%w: failed to save debit transaction: %v (account revert attempt made)", domain.ErrTransferFailed, err)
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
		// The original error (err) is more important to return.
		return fmt.Errorf("%w: failed to save credit transaction: %v (account revert attempt made; debit transaction may be orphaned)", domain.ErrTransferFailed, err)
	}

	return nil
}

func (s *AccountServiceImpl) GetAccountStatement(accountID string) ([]domain.Transaction, error) {
	_, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, fmt.Errorf("failed to find account for statement: %w", err)
	}
	return s.transactionRepo.FindByAccountID(accountID)
}

func (s *AccountServiceImpl) GetConsolidatedStatement() ([]domain.Transaction, error) {
	return s.transactionRepo.FindAll()
}

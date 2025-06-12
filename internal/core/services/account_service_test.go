package services_test

import (
	"errors"
	"financial-control/internal/core/domain"
	"financial-control/internal/core/services"
	"financial-control/internal/core/services/mocks"
	"financial-control/internal/core/ports" // May not be needed if all errors are domain errors
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateAccount_Success(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, nil)

	accountName := "Test Account"

	mockAccountRepo.On("Save", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.Name == accountName && acc.Balance == 0 && acc.ID != ""
	})).Return(nil)

	createdAccount, err := accountService.CreateAccount(accountName)

	assert.NoError(t, err)
	assert.NotNil(t, createdAccount)
	assert.Equal(t, accountName, createdAccount.Name)
	assert.Equal(t, float64(0), createdAccount.Balance)
	assert.NotEmpty(t, createdAccount.ID)
	mockAccountRepo.AssertExpectations(t)
}

func TestCreateAccount_EmptyName(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, nil)

	_, err := accountService.CreateAccount("")
	assert.ErrorIs(t, err, domain.ErrInvalidInputParameter)
	mockAccountRepo.AssertNotCalled(t, "Save", mock.Anything)
}

func TestCreateAccount_RepositoryError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, nil)

	accountName := "Test Account Error"
	expectedRepoError := errors.New("repository save error") // This is a generic repo error

	mockAccountRepo.On("Save", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.Name == accountName
	})).Return(expectedRepoError)

	_, err := accountService.CreateAccount(accountName)

	assert.Error(t, err) // Service returns it directly
	assert.Equal(t, expectedRepoError, err)
	mockAccountRepo.AssertExpectations(t)
}

// New test case for PostTransaction with zero amount
func TestPostTransaction_ZeroAmount(t *testing.T) {
	accountService := services.NewAccountService(nil, nil) // No repo calls needed
	_, err := accountService.PostTransaction(uuid.NewString(), domain.Credit, 0, "Test")
	assert.ErrorIs(t, err, domain.ErrAmountMustBePositive)
}

// New test case for PostTransaction with negative amount
func TestPostTransaction_NegativeAmount(t *testing.T) {
	accountService := services.NewAccountService(nil, nil) // No repo calls needed
	_, err := accountService.PostTransaction(uuid.NewString(), domain.Credit, -10, "Test")
	assert.ErrorIs(t, err, domain.ErrAmountMustBePositive)
}

func TestPostTransaction_InvalidTransactionType(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, nil)
	accountID := uuid.NewString()
	account := domain.Account{ID: accountID, Name: "Test Account", Balance: 100.0}

	mockAccountRepo.On("FindByID", accountID).Return(account, nil)

	_, err := accountService.PostTransaction(accountID, "invalid_type", 50.0, "Test")
	assert.ErrorIs(t, err, domain.ErrInvalidInputParameter) // Assuming this error for now
	mockAccountRepo.AssertExpectations(t)
}

func TestPostTransaction_Success_Credit(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	initialBalance := 100.0
	amount := 50.0
	description := "Credit transaction"

	account := domain.Account{ID: accountID, Name: "Test Account", Balance: initialBalance}

	mockAccountRepo.On("FindByID", accountID).Return(account, nil)
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == accountID && acc.Balance == initialBalance+amount
	})).Return(nil)
	mockTransactionRepo.On("Save", mock.MatchedBy(func(tx domain.Transaction) bool {
		return tx.AccountID == accountID && tx.Type == domain.Credit && tx.Amount == amount && tx.Description == description
	})).Return(nil)

	tx, err := accountService.PostTransaction(accountID, domain.Credit, amount, description)

	assert.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, amount, tx.Amount)
	assert.Equal(t, domain.Credit, tx.Type)
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
}

func TestPostTransaction_Success_Debit(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	initialBalance := 100.0
	amount := 30.0
	description := "Debit transaction"

	account := domain.Account{ID: accountID, Name: "Test Account", Balance: initialBalance}

	mockAccountRepo.On("FindByID", accountID).Return(account, nil)
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == accountID && acc.Balance == initialBalance-amount
	})).Return(nil)
	mockTransactionRepo.On("Save", mock.MatchedBy(func(tx domain.Transaction) bool {
		return tx.AccountID == accountID && tx.Type == domain.Debit && tx.Amount == amount
	})).Return(nil)

	tx, err := accountService.PostTransaction(accountID, domain.Debit, amount, description)

	assert.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, amount, tx.Amount)
	assert.Equal(t, domain.Debit, tx.Type)
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
}


func TestPostTransaction_AccountNotFound(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	// Simulate repository returning domain.ErrAccountNotFound directly
	mockAccountRepo.On("FindByID", accountID).Return(domain.Account{}, domain.ErrAccountNotFound)

	_, err := accountService.PostTransaction(accountID, domain.Credit, 50.0, "Test")

	assert.ErrorIs(t, err, domain.ErrAccountNotFound)
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNotCalled(t, "Save", mock.Anything)
	mockAccountRepo.AssertNotCalled(t, "Update", mock.Anything)
}

func TestPostTransaction_InsufficientFunds(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	account := domain.Account{ID: accountID, Name: "Test Account", Balance: 20.0}

	mockAccountRepo.On("FindByID", accountID).Return(account, nil)

	_, err := accountService.PostTransaction(accountID, domain.Debit, 50.0, "Test Debit")
	assert.ErrorIs(t, err, domain.ErrInsufficientFunds)
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNotCalled(t, "Save", mock.Anything)
	mockAccountRepo.AssertNotCalled(t, "Update", mock.Anything)
}


func TestPostTransaction_UpdateAccountError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	account := domain.Account{ID: accountID, Name: "Test Account", Balance: 100.0}
	updateError := errors.New("update error")

	mockAccountRepo.On("FindByID", accountID).Return(account, nil)
	mockTransactionRepo.On("Save", mock.AnythingOfType("domain.Transaction")).Return(nil)
	mockAccountRepo.On("Update", mock.AnythingOfType("domain.Account")).Return(updateError)

	_, err := accountService.PostTransaction(accountID, domain.Credit, 50.0, "Test")

	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrAccountUpdateFailed) // Check for the wrapper
	assert.Contains(t, err.Error(), updateError.Error())   // Check for underlying error message
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
}

func TestPostTransaction_SaveTransactionError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	account := domain.Account{ID: accountID, Name: "Test Account", Balance: 100.0}
	saveError := errors.New("save transaction error")

	mockAccountRepo.On("FindByID", accountID).Return(account, nil)
	mockTransactionRepo.On("Save", mock.AnythingOfType("domain.Transaction")).Return(saveError)

	_, err := accountService.PostTransaction(accountID, domain.Credit, 50.0, "Test")

	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrTransactionSaveFailed) // Check for the wrapper
	assert.Contains(t, err.Error(), saveError.Error())      // Check for underlying error message
	mockAccountRepo.AssertExpectations(t)                   // FindByID called
	mockAccountRepo.AssertNotCalled(t, "Update", mock.Anything) // Update should not be called if tx save fails
	mockTransactionRepo.AssertExpectations(t)
}

func TestTransferFunds_Success(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()
	amount := 50.0
	description := "Test Transfer"

	fromAccount := domain.Account{ID: fromAccountID, Name: "From Account", Balance: 100.0}
	toAccount := domain.Account{ID: toAccountID, Name: "To Account", Balance: 20.0}

	mockAccountRepo.On("FindByID", fromAccountID).Return(fromAccount, nil).Once()
	mockAccountRepo.On("FindByID", toAccountID).Return(toAccount, nil).Once()

	// Expect FromAccount update
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == fromAccountID && acc.Balance == fromAccount.Balance-amount
	})).Return(nil).Once()

	// Expect ToAccount update
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == toAccountID && acc.Balance == toAccount.Balance+amount
	})).Return(nil).Once()

	// Expect Debit Transaction save
	mockTransactionRepo.On("Save", mock.MatchedBy(func(tx domain.Transaction) bool {
		return tx.AccountID == fromAccountID && tx.Type == domain.Debit && tx.Amount == amount
	})).Return(nil).Once()

	// Expect Credit Transaction save
	mockTransactionRepo.On("Save", mock.MatchedBy(func(tx domain.Transaction) bool {
		return tx.AccountID == toAccountID && tx.Type == domain.Credit && tx.Amount == amount
	})).Return(nil).Once()

	err := accountService.TransferFunds(fromAccountID, toAccountID, amount, description)

	assert.NoError(t, err)
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
}

func TestTransferFunds_FromAccountNotFound(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, nil)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()

	// Simulate repository returning domain.ErrAccountNotFound
	mockAccountRepo.On("FindByID", fromAccountID).Return(domain.Account{}, domain.ErrAccountNotFound).Once()

	err := accountService.TransferFunds(fromAccountID, toAccountID, 50.0, "Test")

	assert.ErrorIs(t, err, domain.ErrAccountNotFound)
	assert.Contains(t, err.Error(), fmt.Sprintf("source account %s not found", fromAccountID))
	mockAccountRepo.AssertExpectations(t)
}

func TestTransferFunds_ToAccountNotFound(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, nil)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()
	fromAccount := domain.Account{ID: fromAccountID, Name: "From Account", Balance: 100.0}

	mockAccountRepo.On("FindByID", fromAccountID).Return(fromAccount, nil).Once()
	// Simulate repository returning domain.ErrAccountNotFound for the destination account
	mockAccountRepo.On("FindByID", toAccountID).Return(domain.Account{}, domain.ErrAccountNotFound).Once()

	err := accountService.TransferFunds(fromAccountID, toAccountID, 50.0, "Test")

	assert.ErrorIs(t, err, domain.ErrAccountNotFound)
	assert.Contains(t, err.Error(), fmt.Sprintf("destination account %s not found", toAccountID))
	mockAccountRepo.AssertExpectations(t)
}

func TestTransferFunds_InsufficientFunds(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, nil)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()
	fromAccount := domain.Account{ID: fromAccountID, Name: "From Account", Balance: 20.0} // Not enough
	toAccount := domain.Account{ID: toAccountID, Name: "To Account", Balance: 100.0}

	mockAccountRepo.On("FindByID", fromAccountID).Return(fromAccount, nil)
	mockAccountRepo.On("FindByID", toAccountID).Return(toAccount, nil)

	err := accountService.TransferFunds(fromAccountID, toAccountID, 50.0, "Test")

	assert.ErrorIs(t, err, domain.ErrInsufficientFunds)
	mockAccountRepo.AssertExpectations(t)
}

// New test cases for TransferFunds
func TestTransferFunds_ZeroAmount(t *testing.T) {
	accountService := services.NewAccountService(nil, nil)
	err := accountService.TransferFunds(uuid.NewString(), uuid.NewString(), 0, "Test")
	assert.ErrorIs(t, err, domain.ErrAmountMustBePositive)
}

func TestTransferFunds_NegativeAmount(t *testing.T) {
	accountService := services.NewAccountService(nil, nil)
	err := accountService.TransferFunds(uuid.NewString(), uuid.NewString(), -50, "Test")
	assert.ErrorIs(t, err, domain.ErrAmountMustBePositive)
}

func TestTransferFunds_SameAccount(t *testing.T) {
	accountService := services.NewAccountService(nil, nil)
	accountID := uuid.NewString()
	err := accountService.TransferFunds(accountID, accountID, 50, "Test")
	assert.ErrorIs(t, err, domain.ErrSameAccountTransfer)
}

func TestTransferFunds_UpdateFromAccountError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()
	fromAccount := domain.Account{ID: fromAccountID, Name: "From Account", Balance: 100.0}
	toAccount := domain.Account{ID: toAccountID, Name: "To Account", Balance: 20.0}
	updateError := errors.New("update from account error")

	mockAccountRepo.On("FindByID", fromAccountID).Return(fromAccount, nil)
	mockAccountRepo.On("FindByID", toAccountID).Return(toAccount, nil)
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == fromAccountID
	})).Return(updateError)

	err := accountService.TransferFunds(fromAccountID, toAccountID, 50.0, "Test")

	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrTransferFailed)
	assert.Contains(t, err.Error(), updateError.Error())
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNotCalled(t, "Save", mock.Anything)
}

func TestTransferFunds_UpdateToAccountError_RevertFromSuccess(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()
	originalFromBalance := 100.0
	amount := 50.0

	fromAccount := domain.Account{ID: fromAccountID, Name: "From Account", Balance: originalFromBalance}
	toAccount := domain.Account{ID: toAccountID, Name: "To Account", Balance: 20.0}
	updateToError := errors.New("update to account error")

	mockAccountRepo.On("FindByID", fromAccountID).Return(fromAccount, nil)
	mockAccountRepo.On("FindByID", toAccountID).Return(toAccount, nil)

	// Successful update of FromAccount
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == fromAccountID && acc.Balance == originalFromBalance-amount
	})).Return(nil).Once()

	// Failed update of ToAccount
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == toAccountID
	})).Return(updateToError).Once()

	// Successful revert of FromAccount
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == fromAccountID && acc.Balance == originalFromBalance // Reverted balance
	})).Return(nil).Once()

	err := accountService.TransferFunds(fromAccountID, toAccountID, amount, "Test")

	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrTransferFailed)
	assert.Contains(t, err.Error(), updateToError.Error())
	assert.Contains(t, err.Error(), "(source account revert attempt made)")
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNotCalled(t, "Save", mock.Anything)
}

func TestTransferFunds_UpdateToAccountError_RevertFromError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()
	originalFromBalance := 100.0
	amount := 50.0

	fromAccount := domain.Account{ID: fromAccountID, Name: "From Account", Balance: originalFromBalance}
	toAccount := domain.Account{ID: toAccountID, Name: "To Account", Balance: 20.0}
	updateToError := errors.New("update to account error")
	revertError := errors.New("revert from account error")

	mockAccountRepo.On("FindByID", fromAccountID).Return(fromAccount, nil)
	mockAccountRepo.On("FindByID", toAccountID).Return(toAccount, nil)

	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool { // Update From
		return acc.ID == fromAccountID && acc.Balance == originalFromBalance-amount
	})).Return(nil).Once()
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool { // Update To (fails)
		return acc.ID == toAccountID
	})).Return(updateToError).Once()
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool { // Revert From (fails)
		return acc.ID == fromAccountID && acc.Balance == originalFromBalance
	})).Return(revertError).Once()

	err := accountService.TransferFunds(fromAccountID, toAccountID, amount, "Test")

	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrTransferFailed)
	assert.Contains(t, err.Error(), updateToError.Error())
	assert.Contains(t, err.Error(), revertError.Error()) // Check that the revert error is also part of the message
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNotCalled(t, "Save", mock.Anything)
}

func TestTransferFunds_SaveDebitTransactionError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()
	originalFromBalance := 100.0
	originalToBalance := 20.0
	amount := 50.0
	saveDebitError := errors.New("save debit error")

	fromAccount := domain.Account{ID: fromAccountID, Name: "From Account", Balance: originalFromBalance}
	toAccount := domain.Account{ID: toAccountID, Name: "To Account", Balance: originalToBalance}

	mockAccountRepo.On("FindByID", fromAccountID).Return(fromAccount, nil)
	mockAccountRepo.On("FindByID", toAccountID).Return(toAccount, nil)

	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool { // Update From
		return acc.ID == fromAccountID && acc.Balance == originalFromBalance-amount
	})).Return(nil)
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool { // Update To
		return acc.ID == toAccountID && acc.Balance == originalToBalance+amount
	})).Return(nil)

	mockTransactionRepo.On("Save", mock.MatchedBy(func(tx domain.Transaction) bool { // Save Debit (fails)
		return tx.AccountID == fromAccountID && tx.Type == domain.Debit
	})).Return(saveDebitError)

	// Revert attempts
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool { // Revert From
		return acc.ID == fromAccountID && acc.Balance == originalFromBalance
	})).Return(nil)
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool { // Revert To
		return acc.ID == toAccountID && acc.Balance == originalToBalance
	})).Return(nil)

	err := accountService.TransferFunds(fromAccountID, toAccountID, amount, "Test")
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrTransferFailed)
	assert.Contains(t, err.Error(), saveDebitError.Error())
	assert.Contains(t, err.Error(), "(account revert attempt made)")
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNumberOfCalls(t, "Save", 1)
}

func TestTransferFunds_SaveCreditTransactionError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	fromAccountID := uuid.NewString()
	toAccountID := uuid.NewString()
	originalFromBalance := 100.0
	originalToBalance := 20.0
	amount := 50.0
	saveCreditError := errors.New("save credit error")

	fromAccount := domain.Account{ID: fromAccountID, Name: "From Account", Balance: originalFromBalance}
	toAccount := domain.Account{ID: toAccountID, Name: "To Account", Balance: originalToBalance}

	mockAccountRepo.On("FindByID", fromAccountID).Return(fromAccount, nil)
	mockAccountRepo.On("FindByID", toAccountID).Return(toAccount, nil)
	mockAccountRepo.On("Update", mock.AnythingOfType("domain.Account")).Return(nil) // Covers both account updates

	mockTransactionRepo.On("Save", mock.MatchedBy(func(tx domain.Transaction) bool { // Save Debit (success)
		return tx.AccountID == fromAccountID && tx.Type == domain.Debit
	})).Return(nil)
	mockTransactionRepo.On("Save", mock.MatchedBy(func(tx domain.Transaction) bool { // Save Credit (fails)
		return tx.AccountID == toAccountID && tx.Type == domain.Credit
	})).Return(saveCreditError)

	// Revert attempts for accounts
	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
    return acc.ID == fromAccountID && acc.Balance == originalFromBalance
	})).Return(nil).Times(1) // Expect specific revert for fromAccount

	mockAccountRepo.On("Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == toAccountID && acc.Balance == originalToBalance
	})).Return(nil).Times(1) // Expect specific revert for toAccount


	err := accountService.TransferFunds(fromAccountID, toAccountID, amount, "Test")
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrTransferFailed)
	assert.Contains(t, err.Error(), saveCreditError.Error())
	assert.Contains(t, err.Error(), "(account revert attempt made; debit transaction may be orphaned)")

	// We need to be careful with AssertExpectations if Update has multiple different calls
	// For FromAccount: initial update, then revert
	// For ToAccount: initial update, then revert
	mockAccountRepo.AssertCalled(t, "Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == fromAccountID && acc.Balance == originalFromBalance-amount
	}))
	mockAccountRepo.AssertCalled(t, "Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == toAccountID && acc.Balance == originalToBalance+amount
	}))
	// Assert the reverts specifically
	mockAccountRepo.AssertCalled(t, "Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == fromAccountID && acc.Balance == originalFromBalance
	}))
	mockAccountRepo.AssertCalled(t, "Update", mock.MatchedBy(func(acc domain.Account) bool {
		return acc.ID == toAccountID && acc.Balance == originalToBalance
	}))

	mockTransactionRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNumberOfCalls(t, "Save", 2) // Both save attempts
}


func TestGetAccountStatement_Success(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	expectedTransactions := []domain.Transaction{
		{ID: uuid.NewString(), AccountID: accountID, Type: domain.Credit, Amount: 100.0, Timestamp: time.Now()},
	}
	account := domain.Account{ID: accountID, Name: "Test Acc", Balance: 100}


	mockAccountRepo.On("FindByID", accountID).Return(account, nil) // Service checks if account exists
	mockTransactionRepo.On("FindByAccountID", accountID).Return(expectedTransactions, nil)

	transactions, err := accountService.GetAccountStatement(accountID)

	assert.NoError(t, err)
	assert.Equal(t, expectedTransactions, transactions)
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
}

func TestGetAccountStatement_AccountNotFound(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	// Simulate repository returning domain.ErrAccountNotFound
	mockAccountRepo.On("FindByID", accountID).Return(domain.Account{}, domain.ErrAccountNotFound)

	_, err := accountService.GetAccountStatement(accountID)

	assert.ErrorIs(t, err, domain.ErrAccountNotFound)
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNotCalled(t, "FindByAccountID", mock.Anything)
}

func TestGetAccountStatement_OtherRepoError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	genericError := errors.New("some generic repository error")

	// Simulate FindByID returning a generic error
	mockAccountRepo.On("FindByID", accountID).Return(domain.Account{}, genericError)

	_, err := accountService.GetAccountStatement(accountID)

	assert.Error(t, err)
	assert.NotErrorIs(t, err, domain.ErrAccountNotFound) // Ensure it's not mistaken for AccountNotFound
	assert.Contains(t, err.Error(), "failed to find account for statement") // Check for wrapping
	assert.ErrorIs(t, err, genericError) // Check for the underlying generic error
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertNotCalled(t, "FindByAccountID", mock.Anything)
}

func TestGetAccountStatement_TransactionRepoError(t *testing.T) {
	mockAccountRepo := new(mocks.AccountRepositoryMock)
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(mockAccountRepo, mockTransactionRepo)

	accountID := uuid.NewString()
	account := domain.Account{ID: accountID, Name: "Test Acc", Balance: 100}
	repoError := errors.New("transaction repo error")

	mockAccountRepo.On("FindByID", accountID).Return(account, nil)
	mockTransactionRepo.On("FindByAccountID", accountID).Return(nil, repoError)

	_, err := accountService.GetAccountStatement(accountID)

	assert.Error(t, err)
	assert.Equal(t, repoError, err)
	mockAccountRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
}


func TestGetConsolidatedStatement_Success(t *testing.T) {
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	// AccountRepo not strictly needed for this specific method if it only calls transactionRepo
	accountService := services.NewAccountService(nil, mockTransactionRepo)

	expectedTransactions := []domain.Transaction{
		{ID: uuid.NewString(), AccountID: uuid.NewString(), Type: domain.Credit, Amount: 100.0},
		{ID: uuid.NewString(), AccountID: uuid.NewString(), Type: domain.Debit, Amount: 50.0},
	}

	mockTransactionRepo.On("FindAll").Return(expectedTransactions, nil)

	transactions, err := accountService.GetConsolidatedStatement()

	assert.NoError(t, err)
	assert.Equal(t, expectedTransactions, transactions)
	mockTransactionRepo.AssertExpectations(t)
}

func TestGetConsolidatedStatement_RepositoryError(t *testing.T) {
	mockTransactionRepo := new(mocks.TransactionRepositoryMock)
	accountService := services.NewAccountService(nil, mockTransactionRepo)
	expectedError := errors.New("repo findall error")

	mockTransactionRepo.On("FindAll").Return(nil, expectedError)

	_, err := accountService.GetConsolidatedStatement()

	assert.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockTransactionRepo.AssertExpectations(t)
}

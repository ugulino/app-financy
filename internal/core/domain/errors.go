package domain

import "errors"

// Service and Domain level errors
var (
	// ErrInvalidInputParameter indicates a general issue with input parameters provided to a service method.
	ErrInvalidInputParameter = errors.New("invalid input parameter")

	// ErrAmountMustBePositive indicates that a transaction or transfer amount was not positive.
	ErrAmountMustBePositive = errors.New("amount must be positive")

	// ErrSameAccountTransfer indicates an attempt to transfer funds to the same account.
	ErrSameAccountTransfer = errors.New("source and destination accounts cannot be the same")

	// ErrTransferFailed indicates a general failure during the fund transfer process.
	// It's intended to be a wrapper for more specific errors encountered during the steps of a transfer.
	ErrTransferFailed = errors.New("fund transfer failed")

	// ErrAccountOperationFailed indicates a general failure during an account operation
	// that isn't covered by more specific errors like insufficient funds or account not found.
	ErrAccountOperationFailed = errors.New("account operation failed")

	// ErrTransactionSaveFailed indicates that saving a transaction record failed.
	ErrTransactionSaveFailed = errors.New("transaction save failed")

	// ErrAccountUpdateFailed indicates that updating an account's balance or details failed,
	// often after a transaction has been recorded.
	ErrAccountUpdateFailed = errors.New("account update failed")

	// ErrAccountNotFound indicates that an account could not be found.
	ErrAccountNotFound = errors.New("account not found")

	// ErrInsufficientFunds indicates that an account does not have sufficient funds for a debit operation.
	ErrInsufficientFunds = errors.New("insufficient funds")
)

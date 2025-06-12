package http

import (
	"encoding/csv"
	"encoding/json"
	"financial-control/internal/core/domain"
	"financial-control/internal/core/services"
	"fmt"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

// --- Request/Response Structs ---

// CreateAccountRequest represents the request body for creating a new account
type CreateAccountRequest struct {
	Name string `json:"name" example:"My Bank Account"`
}

// PostTransactionRequest represents the request body for posting a transaction
type PostTransactionRequest struct {
	Type        string  `json:"type" example:"credit"` // "debit" or "credit"
	Amount      float64 `json:"amount" example:"100.50"`
	Description string  `json:"description" example:"Salary deposit"`
}

// TransferFundsRequest represents the request body for transferring funds between accounts
type TransferFundsRequest struct {
	FromAccountID string  `json:"from_account_id" example:"uuid1"`
	ToAccountID   string  `json:"to_account_id" example:"uuid2"`
	Amount        float64 `json:"amount" example:"50.00"`
	Description   string  `json:"description" example:"Payment for services"`
}

// --- AccountHandler ---

type AccountHandler struct {
	service *services.AccountServiceImpl
}

func NewAccountHandler(service *services.AccountServiceImpl) *AccountHandler {
	return &AccountHandler{service: service}
}

// --- Helper Functions ---

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Failed to marshal JSON response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// --- Handler Methods ---

// @Summary Create a new bank account
// @Description Create a new bank account with the specified name
// @Tags accounts
// @Accept json
// @Produce json
// @Param request body CreateAccountRequest true "Account creation request"
// @Success 201 {object} domain.Account
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /accounts [post]
func (h *AccountHandler) CreateAccountHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Account name cannot be empty")
		return
	}

	account, err := h.service.CreateAccount(req.Name)
	if err != nil {
		// This could be more granular, e.g. checking for specific error types
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, account)
}

// @Summary Post a transaction to an account
// @Description Post a debit or credit transaction to the specified account
// @Tags accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param request body PostTransactionRequest true "Transaction request"
// @Success 201 {object} domain.Transaction
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /accounts/{id}/transactions [post]
func (h *AccountHandler) PostTransactionHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID, ok := vars["id"]
	if !ok {
		respondWithError(w, http.StatusBadRequest, "Account ID is missing in URL path")
		return
	}

	var req PostTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	var transactionType domain.TransactionType
	switch strings.ToLower(req.Type) {
	case "debit":
		transactionType = domain.Debit
	case "credit":
		transactionType = domain.Credit
	default:
		respondWithError(w, http.StatusBadRequest, "Invalid transaction type. Must be 'debit' or 'credit'.")
		return
	}

	if req.Amount <= 0 {
		respondWithError(w, http.StatusBadRequest, "Transaction amount must be positive")
		return
	}

	transaction, err := h.service.PostTransaction(accountID, transactionType, req.Amount, req.Description)
	if err != nil {
		if strings.Contains(err.Error(), "account not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "insufficient funds") {
			respondWithError(w, http.StatusConflict, err.Error()) // Or 400 Bad Request
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	respondWithJSON(w, http.StatusCreated, transaction)
}

// @Summary Transfer funds between accounts
// @Description Transfer funds from one account to another
// @Tags transfers
// @Accept json
// @Produce json
// @Param request body TransferFundsRequest true "Transfer request"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /transfers [post]
func (h *AccountHandler) TransferFundsHandler(w http.ResponseWriter, r *http.Request) {
	var req TransferFundsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if err := h.service.TransferFunds(req.FromAccountID, req.ToAccountID, req.Amount, req.Description); err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if strings.Contains(err.Error(), "insufficient funds") || strings.Contains(err.Error(), "cannot be the same") || strings.Contains(err.Error(), "must be positive") {
			respondWithError(w, http.StatusBadRequest, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	respondWithJSON(w, http.StatusNoContent, nil) // Or http.StatusOK with a success message
}

// @Summary Get account statement
// @Description Get the statement for a specific account in JSON format
// @Tags accounts
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {array} domain.Transaction
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /accounts/{id}/statement [get]
func (h *AccountHandler) GetAccountStatementHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID, ok := vars["id"]
	if !ok {
		respondWithError(w, http.StatusBadRequest, "Account ID is missing in URL path")
		return
	}

	transactions, err := h.service.GetAccountStatement(accountID)
	if err != nil {
		if strings.Contains(err.Error(), "account not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	respondWithJSON(w, http.StatusOK, transactions)
}

// @Summary Get account statement in CSV format
// @Description Get the statement for a specific account in CSV format
// @Tags accounts
// @Produce text/csv
// @Param id path string true "Account ID"
// @Success 200 {file} binary
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /accounts/{id}/statement/csv [get]
func (h *AccountHandler) GetAccountStatementCSVHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID, ok := vars["id"]
	if !ok {
		respondWithError(w, http.StatusBadRequest, "Account ID is missing in URL path")
		return
	}

	transactions, err := h.service.GetAccountStatement(accountID)
	if err != nil {
		if strings.Contains(err.Error(), "account not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"statement_%s.csv\"", accountID))

	csvWriter := csv.NewWriter(w)
	defer csvWriter.Flush()

	// Write header
	header := []string{"ID", "AccountID", "Type", "Amount", "Timestamp", "Description"}
	if err := csvWriter.Write(header); err != nil {
		// Hard to send error to client at this point if headers already sent
		http.Error(w, "Failed to write CSV header", http.StatusInternalServerError)
		return
	}

	for _, tx := range transactions {
		record := []string{
			tx.ID,
			tx.AccountID,
			string(tx.Type),
			fmt.Sprintf("%.2f", tx.Amount),
			tx.Timestamp.Format("2006-01-02T15:04:05Z07:00"), // RFC3339
			tx.Description,
		}
		if err := csvWriter.Write(record); err != nil {
			// Log error, client might get partial CSV
			// Consider buffering entire CSV in memory for small datasets to avoid this
			fmt.Printf("Error writing CSV record: %v\n", err) // Log to server console
			return
		}
	}
}

// @Summary Get consolidated statement
// @Description Get the consolidated statement for all accounts in JSON format
// @Tags statements
// @Produce json
// @Success 200 {array} domain.Transaction
// @Failure 500 {object} map[string]string
// @Router /statements/consolidated [get]
func (h *AccountHandler) GetConsolidatedStatementHandler(w http.ResponseWriter, r *http.Request) {
	transactions, err := h.service.GetConsolidatedStatement()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, transactions)
}

// @Summary Get consolidated statement in CSV format
// @Description Get the consolidated statement for all accounts in CSV format
// @Tags statements
// @Produce text/csv
// @Success 200 {file} binary
// @Failure 500 {object} map[string]string
// @Router /statements/consolidated/csv [get]
func (h *AccountHandler) GetConsolidatedStatementCSVHandler(w http.ResponseWriter, r *http.Request) {
	transactions, err := h.service.GetConsolidatedStatement()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=\"consolidated_statement.csv\"")

	csvWriter := csv.NewWriter(w)
	defer csvWriter.Flush()

	header := []string{"ID", "AccountID", "Type", "Amount", "Timestamp", "Description"}
	if err := csvWriter.Write(header); err != nil {
		http.Error(w, "Failed to write CSV header", http.StatusInternalServerError)
		return
	}

	for _, tx := range transactions {
		record := []string{
			tx.ID,
			tx.AccountID,
			string(tx.Type),
			fmt.Sprintf("%.2f", tx.Amount),
			tx.Timestamp.Format("2006-01-02T15:04:05Z07:00"), // RFC3339
			tx.Description,
		}
		if err := csvWriter.Write(record); err != nil {
			fmt.Printf("Error writing CSV record: %v\n", err)
			return
		}
	}
}

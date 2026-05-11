package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/service"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

// AccountHandler handles account HTTP requests.
type AccountHandler struct {
	service *service.AccountService
}

// NewAccountHandler creates a new account handler.
func NewAccountHandler(service *service.AccountService) *AccountHandler {
	return &AccountHandler{
		service: service,
	}
}

// --------------------
// REQUEST / RESPONSE DTOs
// --------------------

type CreateAccountRequest struct {
	CustomerID     int64 `json:"customer_id"`
	InitialDeposit int64 `json:"initial_deposit"`
}

type BalanceResponse struct {
	AccountID int64 `json:"account_id"`
	Balance   int64 `json:"balance"`
}

type TransferFundsRequest struct {
	FromAccountID int64 `json:"from_account_id"`
	ToAccountID   int64 `json:"to_account_id"`
	Amount        int64 `json:"amount"`
}

// --------------------
// CREATE ACCOUNT
// --------------------

// CreateAccount handles account creation requests.
func (h *AccountHandler) CreateAccount(
	w http.ResponseWriter,
	r *http.Request,
) {
	defer r.Body.Close()

	var req CreateAccountRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.CustomerID <= 0 {
		http.Error(w, "invalid customer id", http.StatusBadRequest)
		return
	}

	account, err := h.service.CreateAccount(
		req.CustomerID,
		req.InitialDeposit,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(account)
}

// --------------------
// GET BALANCE
// --------------------

// GetBalance retrieves account balance by account ID.
func (h *AccountHandler) GetBalance(
	w http.ResponseWriter,
	r *http.Request,
) {
	accountIDStr := chi.URLParam(r, "id")

	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil || accountID <= 0 {
		http.Error(w, "invalid account id", http.StatusBadRequest)
		return
	}

	balance, err := h.service.GetBalance(accountID)
	if err != nil {
		if errors.Is(err, store.ErrAccountNotFound) {
			http.Error(w, "account not found", http.StatusNotFound)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(BalanceResponse{
		AccountID: accountID,
		Balance:   balance,
	})
}

// --------------------
// TRANSFER FUNDS
// --------------------

// TransferFunds handles money transfers between accounts.
func (h *AccountHandler) TransferFunds(
	w http.ResponseWriter,
	r *http.Request,
) {
	defer r.Body.Close()

	var req TransferFundsRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.FromAccountID <= 0 || req.ToAccountID <= 0 {
		http.Error(w, "invalid account id", http.StatusBadRequest)
		return
	}

	transfer, err := h.service.TransferFunds(
		req.FromAccountID,
		req.ToAccountID,
		req.Amount,
	)

	if err != nil {

		switch {

		case errors.Is(err, service.ErrInvalidTransferAmount):
			http.Error(w, err.Error(), http.StatusBadRequest)

		case errors.Is(err, service.ErrSameAccountTransfer):
			http.Error(w, err.Error(), http.StatusBadRequest)

		case errors.Is(err, store.ErrInsufficientFunds):
			http.Error(w, err.Error(), http.StatusConflict)

		case errors.Is(err, store.ErrAccountNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)

		default:
			http.Error(
				w,
				"internal server error",
				http.StatusInternalServerError,
			)
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(transfer)
}

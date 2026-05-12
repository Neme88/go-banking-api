package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/service"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

// --------------------
// Handler
// --------------------

type AccountHandler struct {
	service *service.AccountService
}

func NewAccountHandler(service *service.AccountService) *AccountHandler {
	return &AccountHandler{
		service: service,
	}
}

// --------------------
// DTOs
// --------------------

type CreateAccountRequest struct {
	CustomerID     int64 `json:"customer_id"`
	InitialDeposit int64 `json:"initial_deposit"`
}

type TransferFundsRequest struct {
	FromAccountID int64 `json:"from_account_id"`
	ToAccountID   int64 `json:"to_account_id"`
	Amount        int64 `json:"amount"`
}

type CustomerResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AccountResponse struct {
	ID       int64            `json:"id"`
	Customer CustomerResponse `json:"customer"`
	Balance  int64            `json:"balance"`
}

type TransferHistoryResponse struct {
	ID            int64  `json:"id"`
	FromAccountID int64  `json:"from_account_id"`
	ToAccountID   int64  `json:"to_account_id"`
	Amount        int64  `json:"amount"`
	CreatedAt     string `json:"created_at"`
}

// --------------------
// Helpers
// --------------------

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func buildAccountResponse(
	accountID int64,
	customerID int64,
	customerName string,
	balance int64,
) AccountResponse {
	return AccountResponse{
		ID: accountID,
		Customer: CustomerResponse{
			ID:   customerID,
			Name: customerName,
		},
		Balance: balance,
	}
}

// --------------------
// CREATE ACCOUNT
// --------------------

func (h *AccountHandler) CreateAccount(
	w http.ResponseWriter,
	r *http.Request,
) {
	defer r.Body.Close()

	var req CreateAccountRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.CustomerID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid customer id")
		return
	}

	account, err := h.service.CreateAccount(
		req.CustomerID,
		req.InitialDeposit,
	)

	if err != nil {

		switch {

		case errors.Is(err, store.ErrCustomerNotFound):
			writeError(w, http.StatusBadRequest, "invalid customer id")

		case errors.Is(err, service.ErrInvalidInitialDeposit):
			writeError(w, http.StatusBadRequest, err.Error())

		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	customer, err := h.service.GetCustomer(account.CustomerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "customer lookup failed")
		return
	}

	response := buildAccountResponse(
		account.ID,
		customer.ID,
		customer.Name,
		account.Balance,
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(response)
}

// --------------------
// GET BALANCE
// --------------------

func (h *AccountHandler) GetBalance(
	w http.ResponseWriter,
	r *http.Request,
) {
	accountIDStr := chi.URLParam(r, "id")

	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil || accountID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid account id")
		return
	}

	account, err := h.service.GetAccount(accountID)
	if err != nil {

		if errors.Is(err, store.ErrAccountNotFound) {
			writeError(w, http.StatusNotFound, "account not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	customer, err := h.service.GetCustomer(account.CustomerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "customer lookup failed")
		return
	}

	response := buildAccountResponse(
		account.ID,
		customer.ID,
		customer.Name,
		account.Balance,
	)

	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(response)
}

// --------------------
// TRANSFER FUNDS
// --------------------

func (h *AccountHandler) TransferFunds(
	w http.ResponseWriter,
	r *http.Request,
) {
	defer r.Body.Close()

	var req TransferFundsRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.FromAccountID <= 0 || req.ToAccountID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid account id")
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
			writeError(w, http.StatusBadRequest, err.Error())

		case errors.Is(err, service.ErrSameAccountTransfer):
			writeError(w, http.StatusBadRequest, err.Error())

		case errors.Is(err, store.ErrInsufficientFunds):
			writeError(w, http.StatusConflict, err.Error())

		case errors.Is(err, store.ErrAccountNotFound):
			writeError(w, http.StatusNotFound, err.Error())

		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(transfer)
}

// --------------------
// GET TRANSFER HISTORY
// --------------------

func (h *AccountHandler) GetTransferHistory(w http.ResponseWriter, r *http.Request) {
	accountIDStr := chi.URLParam(r, "id")

	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil || accountID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid account id")
		return
	}

	transfers, err := h.service.GetTransferHistory(accountID)
	if err != nil {
		if errors.Is(err, store.ErrAccountNotFound) {
			writeError(w, http.StatusNotFound, "account not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response := make([]TransferHistoryResponse, 0, len(transfers))

	for _, t := range transfers {
		response = append(response, TransferHistoryResponse{
			ID:            t.ID,
			FromAccountID: t.FromAccountID,
			ToAccountID:   t.ToAccountID,
			Amount:        t.Amount,
			CreatedAt:     t.CreatedAt.Format(time.RFC3339),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

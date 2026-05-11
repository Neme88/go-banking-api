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

// CreateAccountRequest represents the account creation payload.
type CreateAccountRequest struct {
	CustomerID     int64 `json:"customer_id"`
	InitialDeposit int64 `json:"initial_deposit"`
}

// CreateAccount handles account creation requests.
func (h *AccountHandler) CreateAccount(
	w http.ResponseWriter,
	r *http.Request,
) {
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

// GetBalance handles retrieving an account balance by ID.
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

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"account_id": accountID,
		"balance":    balance,
	})
}

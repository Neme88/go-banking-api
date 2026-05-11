package handlers

import (
	"encoding/json"
	"net/http"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/service"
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

package service

import (
	"errors"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/models"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

var ErrInvalidInitialDeposit = errors.New("initial deposit cannot be negative")

// AccountService handles account business logic.
type AccountService struct {
	store *store.AccountStore
}

// NewAccountService creates a new account service.
func NewAccountService(store *store.AccountStore) *AccountService {
	return &AccountService{
		store: store,
	}
}

// CreateAccount creates a new bank account.
func (s *AccountService) CreateAccount(
	customerID int64,
	initialDeposit int64,
) (*models.Account, error) {

	if initialDeposit < 0 {
		return nil, ErrInvalidInitialDeposit
	}

	account := &models.Account{
		CustomerID: customerID,
		Balance:    initialDeposit,
	}

	return s.store.Create(account), nil
}

// GetBalance retrieves the balance of an account by ID.
func (s *AccountService) GetBalance(accountID int64) (int64, error) {
	account, err := s.store.GetByID(accountID)
	if err != nil {
		return 0, err
	}

	return account.Balance, nil
}

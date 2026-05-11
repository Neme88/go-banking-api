package service

import (
	"errors"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/models"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

// Errors
var (
	ErrInvalidInitialDeposit = errors.New("initial deposit cannot be negative")
	ErrInvalidTransferAmount = errors.New("transfer amount must be greater than zero")
	ErrSameAccountTransfer   = errors.New("cannot transfer to same account")
)

// AccountService contains business logic for accounts.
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

// GetBalance retrieves account balance.
func (s *AccountService) GetBalance(
	accountID int64,
) (int64, error) {

	account, err := s.store.GetByID(accountID)
	if err != nil {
		return 0, err
	}

	return account.Balance, nil
}

// TransferFunds validates and processes account transfers.
func (s *AccountService) TransferFunds(
	fromAccountID int64,
	toAccountID int64,
	amount int64,
) (*models.Transfer, error) {

	if amount <= 0 {
		return nil, ErrInvalidTransferAmount
	}

	if fromAccountID == toAccountID {
		return nil, ErrSameAccountTransfer
	}

	return s.store.Transfer(
		fromAccountID,
		toAccountID,
		amount,
	)
}

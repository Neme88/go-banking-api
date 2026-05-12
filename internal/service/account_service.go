package service

import (
	"errors"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/models"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

// --------------------
// Domain Errors
// --------------------

var (
	ErrInvalidInitialDeposit = errors.New("initial deposit cannot be negative")
	ErrInvalidTransferAmount = errors.New("transfer amount must be greater than zero")
	ErrSameAccountTransfer   = errors.New("cannot transfer to same account")
)

// --------------------
// Account Service
// --------------------

type AccountService struct {
	store         *store.AccountStore
	customerStore *store.CustomerStore
}

// NewAccountService creates a new account service with required dependencies.
func NewAccountService(
	store *store.AccountStore,
	customerStore *store.CustomerStore,
) *AccountService {
	return &AccountService{
		store:         store,
		customerStore: customerStore,
	}
}

// --------------------
// Create Account
// --------------------

func (s *AccountService) CreateAccount(
	customerID int64,
	initialDeposit int64,
) (*models.Account, error) {

	// Validate customer exists.
	_, err := s.customerStore.GetByID(customerID)
	if err != nil {
		return nil, err
	}

	// Validate deposit.
	if initialDeposit < 0 {
		return nil, ErrInvalidInitialDeposit
	}

	account := &models.Account{
		CustomerID: customerID,
		Balance:    initialDeposit,
	}

	return s.store.Create(account), nil
}

// --------------------
// Get Balance
// --------------------

func (s *AccountService) GetBalance(
	accountID int64,
) (int64, error) {

	account, err := s.store.GetByID(accountID)
	if err != nil {
		return 0, err
	}

	return account.Balance, nil
}

// --------------------
// Get Account
// --------------------

// GetAccount retrieves a full account entity.
func (s *AccountService) GetAccount(
	accountID int64,
) (*models.Account, error) {
	return s.store.GetByID(accountID)
}

// --------------------
// Get Customer
// --------------------

// GetCustomer retrieves customer details.
func (s *AccountService) GetCustomer(
	customerID int64,
) (*models.Customer, error) {
	return s.customerStore.GetByID(customerID)
}

// --------------------
// Transfer Funds
// --------------------

func (s *AccountService) TransferFunds(
	fromAccountID int64,
	toAccountID int64,
	amount int64,
) (*models.Transfer, error) {

	// Validate amount.
	if amount <= 0 {
		return nil, ErrInvalidTransferAmount
	}

	// Prevent self-transfer.
	if fromAccountID == toAccountID {
		return nil, ErrSameAccountTransfer
	}

	// Delegate atomic transfer to store layer.
	return s.store.Transfer(
		fromAccountID,
		toAccountID,
		amount,
	)
}

// GetTransferHistory returns transfer history for an account.
func (s *AccountService) GetTransferHistory(accountID int64) ([]*models.Transfer, error) {
	_, err := s.store.GetByID(accountID)
	if err != nil {
		return nil, err
	}

	return s.store.GetTransferHistory(accountID)
}

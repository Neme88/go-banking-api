package store

import (
	"errors"
	"sync"
	"time"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/models"
)

// Errors
var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("invalid transfer amount")
)

// AccountStore manages in-memory persistence for accounts and transfers.
type AccountStore struct {
	mu sync.RWMutex

	accounts  map[int64]*models.Account
	transfers map[int64]*models.Transfer

	nextAccountID  int64
	nextTransferID int64
}

// NewAccountStore creates a new in-memory store.
func NewAccountStore() *AccountStore {
	return &AccountStore{
		accounts:       make(map[int64]*models.Account),
		transfers:      make(map[int64]*models.Transfer),
		nextAccountID:  1,
		nextTransferID: 1,
	}
}

// Create stores a new account.
func (s *AccountStore) Create(account *models.Account) *models.Account {
	s.mu.Lock()
	defer s.mu.Unlock()

	account.ID = s.nextAccountID
	s.nextAccountID++

	s.accounts[account.ID] = account

	return account
}

// GetByID retrieves an account by ID.
func (s *AccountStore) GetByID(id int64) (*models.Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	account, ok := s.accounts[id]
	if !ok {
		return nil, ErrAccountNotFound
	}

	return account, nil
}

// Transfer moves money between accounts atomically and records the transaction.
func (s *AccountStore) Transfer(
	fromAccountID int64,
	toAccountID int64,
	amount int64,
) (*models.Transfer, error) {

	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	fromAccount, ok := s.accounts[fromAccountID]
	if !ok {
		return nil, ErrAccountNotFound
	}

	toAccount, ok := s.accounts[toAccountID]
	if !ok {
		return nil, ErrAccountNotFound
	}

	if fromAccount.Balance < amount {
		return nil, ErrInsufficientFunds
	}

	// Atomic balance update
	fromAccount.Balance -= amount
	toAccount.Balance += amount

	// Create transfer record
	transfer := &models.Transfer{
		ID:            s.nextTransferID,
		FromAccountID: fromAccountID,
		ToAccountID:   toAccountID,
		Amount:        amount,
		CreatedAt:     time.Now(),
	}

	s.transfers[transfer.ID] = transfer
	s.nextTransferID++

	return transfer, nil
}

// GetTransferByID retrieves a transfer record.
func (s *AccountStore) GetTransferByID(id int64) (*models.Transfer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	transfer, ok := s.transfers[id]
	if !ok {
		return nil, errors.New("transfer not found")
	}

	return transfer, nil
}

// GetTransferHistory returns all transfers involving an account.
func (s *AccountStore) GetTransferHistory(accountID int64) ([]*models.Transfer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var history []*models.Transfer

	for _, transfer := range s.transfers {
		if transfer.FromAccountID == accountID || transfer.ToAccountID == accountID {
			history = append(history, transfer)
		}
	}

	return history, nil
}

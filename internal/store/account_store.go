package store

import (
	"errors"
	"sync"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/models"
)

var ErrAccountNotFound = errors.New("account not found")

// AccountStore manages account persistence in memory.
type AccountStore struct {
	mu       sync.RWMutex
	accounts map[int64]*models.Account
	nextID   int64
}

// NewAccountStore creates a new account store.
func NewAccountStore() *AccountStore {
	return &AccountStore{
		accounts: make(map[int64]*models.Account),
		nextID:   1,
	}
}

// Create stores a new account safely.
func (s *AccountStore) Create(account *models.Account) *models.Account {
	s.mu.Lock()
	defer s.mu.Unlock()

	account.ID = s.nextID
	s.nextID++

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

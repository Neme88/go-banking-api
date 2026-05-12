package store

import (
	"errors"
	"sync"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/models"
)

var ErrCustomerNotFound = errors.New("customer not found")

// CustomerStore holds in-memory customers (seeded data).
type CustomerStore struct {
	mu        sync.RWMutex
	customers map[int64]*models.Customer
}

// NewCustomerStore seeds predefined customers from the assessment.
func NewCustomerStore() *CustomerStore {
	return &CustomerStore{
		customers: map[int64]*models.Customer{
			1: {ID: 1, Name: "Arisha Barron"},
			2: {ID: 2, Name: "Branden Gibson"},
			3: {ID: 3, Name: "Rhonda Church"},
			4: {ID: 4, Name: "Georgina Hazel"},
		},
	}
}

// GetByID returns a customer by ID.
func (s *CustomerStore) GetByID(id int64) (*models.Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	customer, ok := s.customers[id]
	if !ok {
		return nil, ErrCustomerNotFound
	}

	return customer, nil
}

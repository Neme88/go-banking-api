package service

import (
	"testing"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

func TestCreateAccount(t *testing.T) {
	accountStore := store.NewAccountStore()

	accountService := NewAccountService(accountStore)

	account, err := accountService.CreateAccount(1, 5000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if account.ID != 1 {
		t.Errorf("expected account ID to be 1, got %d", account.ID)
	}

	if account.CustomerID != 1 {
		t.Errorf(
			"expected customer ID to be 1, got %d",
			account.CustomerID,
		)
	}

	if account.Balance != 5000 {
		t.Errorf(
			"expected balance to be 5000, got %d",
			account.Balance,
		)
	}
}

func TestCreateAccountWithNegativeDeposit(t *testing.T) {
	accountStore := store.NewAccountStore()

	accountService := NewAccountService(accountStore)

	_, err := accountService.CreateAccount(1, -100)

	if err == nil {
		t.Fatal("expected error for negative deposit, got nil")
	}

	if err != ErrInvalidInitialDeposit {
		t.Errorf(
			"expected ErrInvalidInitialDeposit, got %v",
			err,
		)
	}
}

package service

import (
	"testing"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/models"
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

func TestGetBalance_Success(t *testing.T) {
	accountStore := store.NewAccountStore()
	accountService := NewAccountService(accountStore)

	acc := &models.Account{
		CustomerID: 1,
		Balance:    5000,
	}

	created := accountStore.Create(acc)

	balance, err := accountService.GetBalance(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if balance != 5000 {
		t.Fatalf("expected balance 5000, got %d", balance)
	}
}

func TestGetBalance_NotFound(t *testing.T) {
	accountStore := store.NewAccountStore()
	accountService := NewAccountService(accountStore)

	_, err := accountService.GetBalance(999)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

package service

import (
	"testing"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

// --------------------
// CREATE ACCOUNT TESTS
// --------------------

func TestCreateAccount_Success(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	account, err := accountService.CreateAccount(1, 5000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if account.ID != 1 {
		t.Errorf("expected account ID 1, got %d", account.ID)
	}

	if account.CustomerID != 1 {
		t.Errorf("expected customer ID 1, got %d", account.CustomerID)
	}

	if account.Balance != 5000 {
		t.Errorf("expected balance 5000, got %d", account.Balance)
	}
}

func TestCreateAccount_InvalidDeposit(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	_, err := accountService.CreateAccount(1, -100)

	if err == nil {
		t.Fatal("expected error for negative deposit")
	}

	if err != ErrInvalidInitialDeposit {
		t.Errorf("expected ErrInvalidInitialDeposit, got %v", err)
	}
}

func TestCreateAccount_InvalidCustomer(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	_, err := accountService.CreateAccount(999, 1000)

	if err == nil {
		t.Fatal("expected error for invalid customer")
	}

	if err != store.ErrCustomerNotFound {
		t.Errorf("expected ErrCustomerNotFound, got %v", err)
	}
}

// --------------------
// GET BALANCE TESTS
// --------------------

func TestGetBalance_Success(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	acc, _ := accountService.CreateAccount(1, 5000)

	balance, err := accountService.GetBalance(acc.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if balance != 5000 {
		t.Errorf("expected balance 5000, got %d", balance)
	}
}

func TestGetBalance_NotFound(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	_, err := accountService.GetBalance(999)

	if err == nil {
		t.Fatal("expected error for missing account")
	}
}

// --------------------
// TRANSFER TESTS
// --------------------

func TestTransferFunds_Success(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	from, _ := accountService.CreateAccount(1, 5000)
	to, _ := accountService.CreateAccount(2, 1000)

	transfer, err := accountService.TransferFunds(from.ID, to.ID, 2000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if transfer.Amount != 2000 {
		t.Errorf("expected transfer 2000, got %d", transfer.Amount)
	}

	updatedFrom, _ := accountStore.GetByID(from.ID)
	updatedTo, _ := accountStore.GetByID(to.ID)

	if updatedFrom.Balance != 3000 {
		t.Errorf("expected sender balance 3000, got %d", updatedFrom.Balance)
	}

	if updatedTo.Balance != 3000 {
		t.Errorf("expected receiver balance 3000, got %d", updatedTo.Balance)
	}
}

func TestTransferFunds_InsufficientBalance(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	from, _ := accountService.CreateAccount(1, 1000)
	to, _ := accountService.CreateAccount(2, 1000)

	_, err := accountService.TransferFunds(from.ID, to.ID, 5000)

	if err == nil {
		t.Fatal("expected insufficient funds error")
	}
}

func TestTransferFunds_InvalidAmount(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	from, _ := accountService.CreateAccount(1, 5000)
	to, _ := accountService.CreateAccount(2, 1000)

	_, err := accountService.TransferFunds(from.ID, to.ID, 0)

	if err == nil {
		t.Fatal("expected invalid amount error")
	}
}

// --------------------
// GET TRANSFER HISTORY TESTS
// --------------------

func TestGetTransferHistory_Success(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	from, _ := accountService.CreateAccount(1, 5000)
	to, _ := accountService.CreateAccount(2, 1000)

	// create transfers
	_, _ = accountService.TransferFunds(from.ID, to.ID, 1000)
	_, _ = accountService.TransferFunds(to.ID, from.ID, 500)

	history, err := accountService.GetTransferHistory(from.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(history) != 2 {
		t.Errorf("expected 2 transfers, got %d", len(history))
	}
}

func TestGetTransferHistory_NoTransfers(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	acc, _ := accountService.CreateAccount(1, 5000)

	history, err := accountService.GetTransferHistory(acc.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(history) != 0 {
		t.Errorf("expected 0 transfers, got %d", len(history))
	}
}

func TestGetTransferHistory_InvalidAccount(t *testing.T) {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()
	accountService := NewAccountService(accountStore, customerStore)

	_, err := accountService.GetTransferHistory(999)

	if err == nil {
		t.Fatal("expected error for invalid account")
	}
}

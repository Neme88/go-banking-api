package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/handlers"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/service"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

// setupRouter builds the full application stack for integration tests.
func setupRouter() http.Handler {
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()

	accountService := service.NewAccountService(accountStore, customerStore)
	accountHandler := handlers.NewAccountHandler(accountService)

	router := chi.NewRouter()

	router.Post("/accounts", accountHandler.CreateAccount)
	router.Get("/accounts/{id}/balance", accountHandler.GetBalance)
	router.Post("/transfers", accountHandler.TransferFunds)

	// ✅ NEW ENDPOINT
	router.Get("/accounts/{id}/transfers", accountHandler.GetTransferHistory)

	return router
}

//
// ----------------------
// CREATE ACCOUNT TESTS
// ----------------------
//

func TestCreateAccountHandler_Success(t *testing.T) {
	router := setupRouter()

	requestBody := []byte(`{
		"customer_id": 1,
		"initial_deposit": 5000
	}`)

	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, recorder.Code)
	}
}

func TestCreateAccountHandler_InvalidJSON(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBuffer([]byte(`invalid-json`)))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestCreateAccountHandler_InvalidCustomerID(t *testing.T) {
	router := setupRouter()

	requestBody := []byte(`{
		"customer_id": 0,
		"initial_deposit": 5000
	}`)

	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestCreateAccountHandler_CustomerNotFound(t *testing.T) {
	router := setupRouter()

	requestBody := []byte(`{
		"customer_id": 999,
		"initial_deposit": 1000
	}`)

	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

//
// ----------------------
// GET BALANCE TESTS
// ----------------------
//

func TestGetBalanceHandler_Success(t *testing.T) {
	router := setupRouter()

	createBody := `{
		"customer_id": 1,
		"initial_deposit": 5000
	}`

	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]interface{}
	_ = json.NewDecoder(rec.Body).Decode(&created)

	id := int(created["id"].(float64))

	req2 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/accounts/%d/balance", id), nil)

	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec2.Code)
	}
}

func TestGetBalanceHandler_InvalidID(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/accounts/abc/balance", nil)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestGetBalanceHandler_AccountNotFound(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/accounts/999/balance", nil)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, recorder.Code)
	}
}

//
// ----------------------
// TRANSFER TESTS
// ----------------------
//

func TestTransferFundsHandler_Success(t *testing.T) {
	router := setupRouter()

	router.ServeHTTP(httptest.NewRecorder(), createAccountReq(1, 5000))
	router.ServeHTTP(httptest.NewRecorder(), createAccountReq(2, 1000))

	body := `{
		"from_account_id": 1,
		"to_account_id": 2,
		"amount": 2000
	}`

	req := httptest.NewRequest(http.MethodPost, "/transfers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
}

func TestTransferFundsHandler_InsufficientFunds(t *testing.T) {
	router := setupRouter()

	router.ServeHTTP(httptest.NewRecorder(), createAccountReq(1, 1000))
	router.ServeHTTP(httptest.NewRecorder(), createAccountReq(2, 1000))

	body := `{
		"from_account_id": 1,
		"to_account_id": 2,
		"amount": 5000
	}`

	req := httptest.NewRequest(http.MethodPost, "/transfers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}

func TestTransferFundsHandler_InvalidAmount(t *testing.T) {
	router := setupRouter()

	body := `{
		"from_account_id": 1,
		"to_account_id": 2,
		"amount": 0
	}`

	req := httptest.NewRequest(http.MethodPost, "/transfers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

//
// ----------------------
// TRANSFER HISTORY TESTS
// ----------------------
//

func TestGetTransferHistoryHandler_Success(t *testing.T) {
	router := setupRouter()

	// create accounts
	router.ServeHTTP(httptest.NewRecorder(), createAccountReq(1, 5000))
	router.ServeHTTP(httptest.NewRecorder(), createAccountReq(2, 1000))

	// create transfers
	router.ServeHTTP(httptest.NewRecorder(), transferReq(1, 2, 1000))
	router.ServeHTTP(httptest.NewRecorder(), transferReq(2, 1, 500))

	req := httptest.NewRequest(http.MethodGet, "/accounts/1/transfers", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response []map[string]interface{}
	_ = json.NewDecoder(rec.Body).Decode(&response)

	if len(response) != 2 {
		t.Fatalf("expected 2 transfers, got %d", len(response))
	}
}

func TestGetTransferHistoryHandler_InvalidID(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/accounts/abc/transfers", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestGetTransferHistoryHandler_AccountNotFound(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/accounts/999/transfers", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

//
// ----------------------
// HELPERS
// ----------------------
//

func createAccountReq(customerID int64, deposit int64) *http.Request {
	body := fmt.Sprintf(`{"customer_id": %d, "initial_deposit": %d}`, customerID, deposit)
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func transferReq(from int64, to int64, amount int64) *http.Request {
	body := fmt.Sprintf(`{
		"from_account_id": %d,
		"to_account_id": %d,
		"amount": %d
	}`, from, to, amount)

	req := httptest.NewRequest(http.MethodPost, "/transfers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

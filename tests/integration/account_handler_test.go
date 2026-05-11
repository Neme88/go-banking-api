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

	accountService := service.NewAccountService(accountStore)

	accountHandler := handlers.NewAccountHandler(accountService)

	router := chi.NewRouter()

	router.Post("/accounts", accountHandler.CreateAccount)
	router.Get("/accounts/{id}/balance", accountHandler.GetBalance)
	router.Post("/transfers", accountHandler.TransferFunds)

	return router
}

// ----------------------
// CREATE ACCOUNT TESTS
// ----------------------

func TestCreateAccountHandler_Success(t *testing.T) {
	router := setupRouter()

	requestBody := []byte(`{
		"customer_id": 1,
		"initial_deposit": 5000
	}`)

	req := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		bytes.NewBuffer(requestBody),
	)

	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusCreated,
			recorder.Code,
		)
	}
}

func TestCreateAccountHandler_InvalidJSON(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		bytes.NewBuffer([]byte(`invalid-json`)),
	)

	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestCreateAccountHandler_InvalidCustomerID(t *testing.T) {
	router := setupRouter()

	requestBody := []byte(`{
		"customer_id": 0,
		"initial_deposit": 5000
	}`)

	req := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		bytes.NewBuffer(requestBody),
	)

	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

// ----------------------
// GET BALANCE TESTS
// ----------------------

func TestGetBalanceHandler_Success(t *testing.T) {
	router := setupRouter()

	// Create account first.
	createBody := `{
		"customer_id": 1,
		"initial_deposit": 5000
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		strings.NewReader(createBody),
	)

	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	var created map[string]interface{}

	_ = json.NewDecoder(rec.Body).Decode(&created)

	id := int(created["id"].(float64))

	// Retrieve balance.
	req2 := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/accounts/%d/balance", id),
		nil,
	)

	rec2 := httptest.NewRecorder()

	router.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			rec2.Code,
		)
	}
}

func TestGetBalanceHandler_InvalidID(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(
		http.MethodGet,
		"/accounts/abc/balance",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestGetBalanceHandler_AccountNotFound(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(
		http.MethodGet,
		"/accounts/999/balance",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}
}

// ----------------------
// TRANSFER TESTS
// ----------------------

func TestTransferFundsHandler_Success(t *testing.T) {
	router := setupRouter()

	// Create sender account.
	createAccountOne := map[string]interface{}{
		"customer_id":     1,
		"initial_deposit": 5000,
	}

	jsonBodyOne, _ := json.Marshal(createAccountOne)

	requestOne := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		bytes.NewBuffer(jsonBodyOne),
	)

	requestOne.Header.Set("Content-Type", "application/json")

	responseOne := httptest.NewRecorder()

	router.ServeHTTP(responseOne, requestOne)

	// Create receiver account.
	createAccountTwo := map[string]interface{}{
		"customer_id":     2,
		"initial_deposit": 1000,
	}

	jsonBodyTwo, _ := json.Marshal(createAccountTwo)

	requestTwo := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		bytes.NewBuffer(jsonBodyTwo),
	)

	requestTwo.Header.Set("Content-Type", "application/json")

	responseTwo := httptest.NewRecorder()

	router.ServeHTTP(responseTwo, requestTwo)

	// Perform transfer.
	transferRequestBody := map[string]interface{}{
		"from_account_id": 1,
		"to_account_id":   2,
		"amount":          2000,
	}

	transferJSON, _ := json.Marshal(transferRequestBody)

	transferRequest := httptest.NewRequest(
		http.MethodPost,
		"/transfers",
		bytes.NewBuffer(transferJSON),
	)

	transferRequest.Header.Set("Content-Type", "application/json")

	transferResponse := httptest.NewRecorder()

	router.ServeHTTP(transferResponse, transferRequest)

	if transferResponse.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusCreated,
			transferResponse.Code,
		)
	}
}

func TestTransferFundsHandler_InsufficientFunds(t *testing.T) {
	router := setupRouter()

	// Create sender account.
	createAccountOne := map[string]interface{}{
		"customer_id":     1,
		"initial_deposit": 1000,
	}

	jsonBodyOne, _ := json.Marshal(createAccountOne)

	requestOne := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		bytes.NewBuffer(jsonBodyOne),
	)

	requestOne.Header.Set("Content-Type", "application/json")

	responseOne := httptest.NewRecorder()

	router.ServeHTTP(responseOne, requestOne)

	// Create receiver account.
	createAccountTwo := map[string]interface{}{
		"customer_id":     2,
		"initial_deposit": 1000,
	}

	jsonBodyTwo, _ := json.Marshal(createAccountTwo)

	requestTwo := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		bytes.NewBuffer(jsonBodyTwo),
	)

	requestTwo.Header.Set("Content-Type", "application/json")

	responseTwo := httptest.NewRecorder()

	router.ServeHTTP(responseTwo, requestTwo)

	// Attempt invalid transfer.
	transferRequestBody := map[string]interface{}{
		"from_account_id": 1,
		"to_account_id":   2,
		"amount":          5000,
	}

	transferJSON, _ := json.Marshal(transferRequestBody)

	transferRequest := httptest.NewRequest(
		http.MethodPost,
		"/transfers",
		bytes.NewBuffer(transferJSON),
	)

	transferRequest.Header.Set("Content-Type", "application/json")

	transferResponse := httptest.NewRecorder()

	router.ServeHTTP(transferResponse, transferRequest)

	if transferResponse.Code != http.StatusConflict {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusConflict,
			transferResponse.Code,
		)
	}
}

func TestTransferFundsHandler_InvalidAmount(t *testing.T) {
	router := setupRouter()

	transferRequestBody := map[string]interface{}{
		"from_account_id": 1,
		"to_account_id":   2,
		"amount":          0,
	}

	transferJSON, _ := json.Marshal(transferRequestBody)

	transferRequest := httptest.NewRequest(
		http.MethodPost,
		"/transfers",
		bytes.NewBuffer(transferJSON),
	)

	transferRequest.Header.Set("Content-Type", "application/json")

	transferResponse := httptest.NewRecorder()

	router.ServeHTTP(transferResponse, transferRequest)

	if transferResponse.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			transferResponse.Code,
		)
	}
}

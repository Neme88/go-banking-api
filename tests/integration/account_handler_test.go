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

// setupRouter builds full application stack for integration tests
func setupRouter() chi.Router {
	accountStore := store.NewAccountStore()
	accountService := service.NewAccountService(accountStore)
	accountHandler := handlers.NewAccountHandler(accountService)

	router := chi.NewRouter()

	router.Post("/accounts", accountHandler.CreateAccount)
	router.Get("/accounts/{id}/balance", accountHandler.GetBalance)

	return router
}

// ----------------------
// CREATE ACCOUNT TESTS
// ----------------------

func TestCreateAccountHandler(t *testing.T) {
	accountStore := store.NewAccountStore()
	accountService := service.NewAccountService(accountStore)
	accountHandler := handlers.NewAccountHandler(accountService)

	router := chi.NewRouter()
	router.Post("/accounts", accountHandler.CreateAccount)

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
		t.Errorf("expected status 201, got %d", recorder.Code)
	}
}

func TestCreateAccountHandlerInvalidJSON(t *testing.T) {
	accountStore := store.NewAccountStore()
	accountService := service.NewAccountService(accountStore)
	accountHandler := handlers.NewAccountHandler(accountService)

	router := chi.NewRouter()
	router.Post("/accounts", accountHandler.CreateAccount)

	req := httptest.NewRequest(
		http.MethodPost,
		"/accounts",
		bytes.NewBuffer([]byte(`invalid-json`)),
	)

	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", recorder.Code)
	}
}

// ----------------------
// GET BALANCE TESTS
// ----------------------

func TestGetBalanceHandler_Success(t *testing.T) {
	router := setupRouter()

	// create account first
	createBody := `{"customer_id":1,"initial_deposit":5000}`
	req := httptest.NewRequest("POST", "/accounts", strings.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var created map[string]interface{}
	_ = json.NewDecoder(rec.Body).Decode(&created)

	id := int(created["id"].(float64))

	// now get balance
	req2 := httptest.NewRequest(
		"GET",
		fmt.Sprintf("/accounts/%d/balance", id),
		nil,
	)

	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec2.Code)
	}
}

func TestGetBalanceHandler_InvalidID(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest("GET", "/accounts/abc/balance", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

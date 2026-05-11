package integration

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/handlers"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/service"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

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
		t.Errorf(
			"expected status 201, got %d",
			recorder.Code,
		)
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
		t.Errorf(
			"expected status 400, got %d",
			recorder.Code,
		)
	}
}

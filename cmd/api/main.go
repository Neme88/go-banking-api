package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/handlers"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/service"
	"git.codesubmit.io/citiq-prepaid/banking-api-ayygfc/internal/store"
)

func main() {

	// -------------------------
	// Store layer initialization
	// -------------------------
	accountStore := store.NewAccountStore()
	customerStore := store.NewCustomerStore()

	// -------------------------
	// Service layer (business logic)
	// -------------------------
	accountService := service.NewAccountService(
		accountStore,
		customerStore,
	)

	// -------------------------
	// Handler layer (HTTP)
	// -------------------------
	accountHandler := handlers.NewAccountHandler(accountService)

	// -------------------------
	// Router setup
	// -------------------------
	router := chi.NewRouter()

	router.Post("/accounts", accountHandler.CreateAccount)
	router.Get("/accounts/{id}/balance", accountHandler.GetBalance)
	router.Post("/transfers", accountHandler.TransferFunds)
	router.Get("/accounts/{id}/transfers", accountHandler.GetTransferHistory)

	// -------------------------
	// Start server
	// -------------------------
	log.Println("server running on :3000")

	if err := http.ListenAndServe(":3000", router); err != nil {
		log.Fatal(err)
	}
}

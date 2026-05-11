package models

// Account represents a customer's bank account.
//
// Monetary values are stored in cents using int64
// to avoid floating-point precision issues.
type Account struct {
	ID         int64 `json:"id"`
	CustomerID int64 `json:"customer_id"`
	Balance    int64 `json:"balance"`
}

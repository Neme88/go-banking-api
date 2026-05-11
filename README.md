# Banking API

A simple internal banking API built in Go as part of the Citiq Prepaid backend engineering assessment.

The application currently supports:

- Creating bank accounts
- Retrieving account balances
- Initial deposits during account creation
- Business validation for invalid deposits
- Concurrency-safe in-memory storage
- Atomic transfer business logic
- Transfer validation rules
- Transfer recording support
- Unit and integration testing

The project is structured using layered architecture principles to separate HTTP concerns, business logic, and persistence.

---

# Current Features

## Implemented Features

- Create bank account
- Retrieve account balance
- Initial deposit validation
- In-memory account persistence
- Concurrency-safe account storage
- Unit tests for business logic
- Integration tests for HTTP lifecycle

---

# Project Structure

```text
.
├── cmd
│   └── api
│       └── main.go
├── docs
│   └── adr
│       ├── ADR-001-project-structure.md
│       ├── ADR-002-in-memory-persistence.md
│       └── assessment.md
├── go.mod
├── go.sum
├── internal
│   ├── handlers
│   │   └── account_handler.go
│   ├── models
│   │   └── account.go
│   ├── service
│   │   ├── account_service.go
│   │   └── account_service_test.go
│   └── store
│       └── account_store.go
├── Makefile
├── README.md
└── tests
    └── integration
        ├── account_handler_test.go
        └── README.md
```

---

# Architecture

The application follows a layered architecture.

| Layer | Responsibility |
|---|---|
| handlers | HTTP request and response handling |
| service | Business logic and validation |
| store | Persistence and concurrency control |
| models | Domain entities |

This separation improves:

- maintainability
- readability
- scalability
- testability

---

# Running the Application

## Start the API server

```bash
go run ./cmd/api
```

The server runs on:

```text
http://localhost:3000
```

---

# Running Tests

## Run all tests

```bash
go test ./...
```

## Run verbose tests

```bash
go test -v ./...
```

---

# Current API Endpoints

## Create Account

### Request

```http
POST /accounts
```

### Example POST Request

```bash
curl -X POST http://localhost:3000/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": 1,
    "initial_deposit": 5000
  }'
```

### Example POST Response

```json
{
  "id": 1,
  "customer_id": 1,
  "balance": 5000
}
```

---

## Get Account Balance

### Request

```http
GET /accounts/{id}/balance
```

### Example GET Request

```bash
curl http://localhost:3000/accounts/1/balance
```

### Example GET Response

```json
{
  "account_id": 1,
  "balance": 5000
}
```

### Error Responses

#### Invalid Account ID

```text
invalid account id
```

HTTP Status:

```text
400 Bad Request
```

---

#### Account Not Found

```text
account not found
```

HTTP Status:

```text
404 Not Found
```

---

# Design Decisions/Concurrency

Transfers are executed atomically under a write lock to prevent partial balance updates during concurrent operations.

## In-memory persistence

The application currently stores data in memory using Go maps.

This approach was intentionally chosen to:

- simplify local execution
- reduce infrastructure complexity
- focus on business logic and architecture

The store layer abstraction allows future migration to persistent database storage with minimal service-layer changes.

---

## Concurrency Safety

The application uses `sync.RWMutex` to protect shared account state.

This ensures:

- safe concurrent reads
- safe concurrent writes
- atomic account creation operations
- safe balance retrieval operations

---

## Monetary Representation

Balances are represented using `int64`.

Floating-point types are intentionally avoided because they can introduce precision issues that are unsafe for financial systems.

This ensures:

- deterministic arithmetic
- no floating-point rounding errors
- financial correctness

---

# Testing Strategy

The project currently includes:

## Unit Tests

Located in:

```text
internal/service/account_service_test.go
```

These tests validate:

- business rules
- account creation logic
- deposit validation
- balance retrieval logic
- account lookup behavior
- transfer execution logic
- insufficient balance validation
- invalid transfer amount validation

---

## Integration Tests

Located in:

```text
tests/integration/account_handler_test.go
```

These tests validate:

- HTTP request lifecycle
- routing
- request validation
- response handling
- end-to-end API behavior

---

# Current Limitations

The current implementation intentionally does not yet include:

- fund transfers
- transfer history
- persistent database storage
- authentication
- transaction logging

These features will be added incrementally in future iterations.

---

# Technical Notes

- Built using Go modules
- Uses the Chi router
- Uses Go standard testing package
- Follows idiomatic Go project structure conventions
- Uses layered architecture for separation of concerns
- Uses `sync.RWMutex` for concurrency safety
- Uses in-memory storage for simplified assessment execution

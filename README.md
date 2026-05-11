# Banking API

A simple internal banking API built in Go as part of the Citiq Prepaid backend engineering assessment.

The application currently supports:

- Creating bank accounts
- Initial deposits during account creation
- Business validation for invalid deposits
- Concurrency-safe in-memory storage
- Unit and integration testing

The project is structured using layered architecture principles to separate HTTP concerns, business logic, and persistence.

---

# Current Features

## Implemented Features

- Create bank account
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

### Example Request

```json
curl -X POST http://localhost:3000/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": 1,
    "initial_deposit": 5000
  }'
```

### Example Response

```json
{
  "id": 1,
  "customer_id": 1,
  "balance": 5000
}
```

---

# Design Decisions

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

---

## Monetary Representation

Balances are represented using `int64`.

Floating-point types are intentionally avoided because they can introduce precision issues that are unsafe for financial systems.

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

---

# Current Limitations

The current implementation intentionally does not yet include:

- balance retrieval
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

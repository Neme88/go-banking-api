# 📦 Banking API

A layered in-memory banking API built in Go as part of the Citiq Prepaid backend engineering assessment.

The system demonstrates clean architecture principles, concurrency-safe in-memory persistence, and full end-to-end API behavior including transfers and transaction history.

---

## 🚀 Features

### ✅ Implemented Features

- Create bank accounts
- Retrieve account balances
- Initial deposit validation
- Customer validation
- In-memory persistence layer
- Concurrency-safe storage with `sync.RWMutex`
- Atomic fund transfers
- Transfer validation rules
- Transfer history tracking
- Full transaction recording
- RESTful HTTP API (Chi router)
- Comprehensive unit tests
- End-to-end integration tests

---

## 🧱 Project Structure

```text
.
├── cmd
│   └── api
│       └── main.go
├── docs
│   └── adr
│       ├── ADR-001-project-structure.md
│       ├── ADR-002-in-memory-persistence.md
│       ├── ADR-003-transfer-atomicity-and-locking-strategy.md
│       └── assessment.md
├── go.mod
├── go.sum
├── internal
│   ├── handlers
│   │   └── account_handler.go
│   ├── models
│   │   ├── account.go
│   │   ├── customer.go
│   │   └── transfer.go
│   ├── service
│   │   ├── account_service.go
│   │   └── account_service_test.go
│   └── store
│       ├── account_store.go
│       └── customer_store.go
├── Makefile
├── README.md
└── tests
    └── integration
        ├── account_handler_test.go
        └── README.md
---
```


## 🏗️ Architecture

The system follows a layered architecture pattern:

| Layer | Responsibility |
|---|---|
| `handlers` | HTTP transport layer (request/response) |
| `service` | Business logic and validation rules |
| `store` | Persistence + concurrency control |
| `models` | Domain entities |

### Benefits

- Clear separation of concerns
- High testability
- Easy future migration to a database
- Isolated business logic
- Maintainable API structure

---

## ⚙️ Running the Application

## Clone Repository

```bash
git clone http://citiq-prepaid-dfxcsf@git.codesubmit.io/citiq-prepaid/banking-api-ayygfc

cd banking-api-ayygfc

```

### Start the server

```bash
go run ./cmd/api
```

Server runs at: `http://localhost:3000`

---

## 🧪 Running Tests

### Run all tests

```bash
go test ./...
```

### Verbose output

```bash
go test -v ./...
```

### Test coverage includes

**Unit tests**
- Account creation logic
- Deposit validation
- Transfer validation rules
- Balance retrieval
- Transfer history logic
- Error handling cases

**Integration tests**
- Full HTTP lifecycle
- Routing correctness
- JSON validation
- End-to-end transfer flow
- Transfer history API validation

---

## 🌐 API Endpoints

### 🟢 Create Account

`POST /accounts`

**Request**
```bash
curl -X POST http://localhost:3000/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": 1,
    "initial_deposit": 5000
  }'
```

**Response**
```json
{
  "id": 1,
  "customer": {
    "id": 1,
    "name": "Arisha Barron"
  },
  "balance": 5000
}
```

---

### 💰 Get Account Balance

`GET /accounts/{id}/balance`

**Request**
```bash
curl http://localhost:3000/accounts/1/balance
```

**Response**
```json
{
  "id": 1,
  "customer": {
    "id": 1,
    "name": "Arisha Barron"
  },
  "balance": 5000
}
```

**Errors**
- `400 Bad Request` → invalid account ID
- `404 Not Found` → account not found

---

### 🔁 Transfer Funds

`POST /transfers`

**Request**
```bash
curl -X POST http://localhost:3000/transfers \
  -H "Content-Type: application/json" \
  -d '{
    "from_account_id": 1,
    "to_account_id": 2,
    "amount": 1000
  }'
```

**Response**
```json
{
  "id": 1,
  "from_account_id": 1,
  "to_account_id": 2,
  "amount": 1000,
  "created_at": "2026-05-12T11:19:36+02:00"
}
```

**Business Rules**
- `amount` must be > 0
- Cannot transfer to the same account
- Sender must have sufficient funds
- Both accounts must exist

---

### 📜 Get Transfer History

`GET /accounts/{id}/transfers`

**Request**
```bash
curl http://localhost:3000/accounts/1/transfers
```

**Response**
```json
[
  {
    "id": 1,
    "from_account_id": 1,
    "to_account_id": 2,
    "amount": 1000,
    "created_at": "2026-05-12T11:19:36+02:00"
  }
]
```

**Behavior**
- Returns all transfers involving the account
- Includes both sent and received transfers
- Returns empty array `[]` if no transfers exist

---

## 🔒 Concurrency & Data Safety

- Uses `sync.RWMutex` for thread safety
- Ensures atomic transfers
- Prevents race conditions on account updates
- Guarantees balance consistency

---

## 💾 Storage Design

- In-memory map-based persistence
- No external database dependency
- Fully abstracted store layer

> **Current limitation:** O(n) scan for transfer history due to in-memory map design (acceptable for the scope of this in-memory assessment)

---

## 💰 Monetary Design

- Uses `int64` for balances
- Avoids floating-point precision issues
- Ensures deterministic financial calculations

---

## 🧪 Testing Strategy

### Unit Tests

**Location:** `internal/service/account_service_test.go`

**Covers:**
- Account lifecycle
- Transfer rules
- Validation logic
- Error cases
- History retrieval logic

### Integration Tests

**Location:** `tests/integration/account_handler_test.go`

**Covers:**
- HTTP request lifecycle
- JSON validation
- Routing correctness
- Full system behavior
- Transfer + history API verification

---

## ⚠️ Known Design Notes

### Account Duplication Behavior

The system currently allows multiple accounts per customer. This is intentional and supports:
- Real-world banking models
- Multi-account ownership per customer

No uniqueness constraint is enforced.

---

## 🧭 Future Improvements

- Persistent database (PostgreSQL / MySQL)
- Authentication layer
- Pagination for transfer history
- Indexing transfers by account (performance optimization)
- Event logging / audit trail
- Transaction IDs across services

---

## 📌 Summary

| Feature | Status |
|---|---|
| Full account lifecycle | ✔ |
| Transfer engine with validation | ✔ |
| Transaction history system | ✔ |
| Thread-safe in-memory storage | ✔ |
| Clean layered architecture | ✔ |
| Complete test coverage (unit + integration) | ✔ |

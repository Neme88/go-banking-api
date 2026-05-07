### Objective

Your assignment is to build an internal API for a fake financial institution using **Go**.

### Brief

While modern banks have evolved to serve a plethora of functions, at their core, banks must provide certain basic features. Today, your task is to build the basic HTTP API for one of those banks! Imagine you are designing a backend API for bank employees. It could ultimately be consumed by multiple frontends (web, iOS, Android etc).

This is a **language-only** exercise: you may use Go’s standard library (`net/http`) or a popular router/framework such as **chi**, **Gin**, or **Echo**. Use **Go modules** (`go mod`) for dependency management.

### Tasks

- There should be API routes that allow them to:
  - Create a new bank account for a customer, with an initial deposit amount. A
    single customer may have multiple bank accounts.
  - Transfer amounts between any two accounts, including those owned by
    different customers.
  - Retrieve balances for a given account.
  - Retrieve transfer history for a given account.
- Write tests for your business logic

Feel free to pre-populate your customers with the following:

```json
[
  {
    "id": 1,
    "name": "Arisha Barron"
  },
  {
    "id": 2,
    "name": "Branden Gibson"
  },
  {
    "id": 3,
    "name": "Rhonda Church"
  },
  {
    "id": 4,
    "name": "Georgina Hazel"
  }
]
```

You are expected to design any other required models and routes for your API.

**Go-specific guidance (non-prescriptive):**

- **Project structure:** Consider separating concerns into packages such as `handlers` (HTTP layer), `service` (business logic), and `store`/`repository` (persistence/in-memory storage). Keep the business logic independent of HTTP where practical.
- **HTTP & JSON:** Use `encoding/json` with clear request/response structs. Validate input and return sensible HTTP status codes (`400`, `404`, `409`, `422`, etc.) with consistent error bodies.
- **Concurrency & safety:** If you keep data in memory, ensure transfers and balance updates are safe under concurrent requests (e.g., via `sync.Mutex`/`sync.RWMutex` or other appropriate synchronization). Think about atomicity for transfers.
- **Naming conventions:** Use Go idioms (e.g., `accountID`, `customerID`, `transferID`; exported identifiers in `PascalCase`, unexported in `camelCase`). Keep interfaces small and focused.
- **Code style:** Run `gofmt`/`goimports`. Optional but encouraged: `golangci-lint`.

### Testing

Write tests for your **business logic** using Go’s standard tooling:

- Use `go test ./...` and the standard `testing` package.
- Helpful libraries (optional): `testify` for assertions, `gomock`/`mockery` for mocks.
- If you choose to test HTTP handlers as well, `net/http/httptest` is the idiomatic approach.

### Evaluation Criteria

- Best practices
- Completeness: did you complete the features?
- Correctness: does the functionality act in sensible, thought-out ways?
- Maintainability: is it written in a clean, maintainable way?
- Testing: is the system adequately tested?
- Documentation: is the API well-documented?

### CodeSubmit

Please organize, design, test and document your code as if it were going into production - then push your changes to the master branch. After you have pushed your code, you may submit the assignment on the assignment page.

All the best and happy coding,

The Citiq Prepaid Team

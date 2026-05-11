# ADR-002: In-memory persistence and concurrency strategy

## Status
Accepted

---

## Context

The banking API assessment requires implementing core banking functionality such as account creation and balance management.

The system needs a persistence strategy that:
- is simple to run locally
- does not require external infrastructure
- supports concurrent requests safely
- allows focus on business logic and architecture

The assessment explicitly permits in-memory storage.

---

## Decision

The application will use:

- in-memory Go maps for persistence
- `sync.RWMutex` for concurrency control
- `int64` for monetary values
- a dedicated store layer to encapsulate persistence logic

Example structure:

```go
type AccountStore struct {
    mu       sync.RWMutex
    accounts map[int64]*models.Account
    nextID   int64
}
```

---

## Rationale

### In-memory storage

Chosen because:

- lightweight for assessment scope
- no external infrastructure required
- simplifies execution and testing
- allows focus on architecture and business logic

The store layer abstraction allows future migration to persistent database storage without major service-layer changes.

---

### RWMutex usage

Go maps are not safe for concurrent access.

`sync.RWMutex` was selected because:

- writes require exclusive locking
- reads can safely execute concurrently
- improves performance over standard mutex in read-heavy scenarios
- ensures thread-safe account creation and retrieval

---

### int64 monetary representation

Floating-point types are unsafe for financial calculations due to precision errors.

`int64` was selected to:

- ensure deterministic arithmetic
- avoid floating-point rounding issues
- align with financial system best practices

---

## Consequences

### Positive

- simple local setup
- fast execution
- concurrency-safe operations
- clean separation of concerns
- easy to test
- easy future migration path

### Negative

- data is lost on application restart
- no transaction durability
- no horizontal scalability
- limited persistence guarantees

---

## Future Considerations

Future improvements may include:

- PostgreSQL persistence layer
- transactional guarantees
- optimistic locking
- distributed state management
- event sourcing
- audit logging

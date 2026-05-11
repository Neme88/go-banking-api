# ADR-003: Atomic transfer consistency and locking strategy

## Status

Accepted

---

## Context

The banking API requires support for transferring funds between accounts.

Transfers involve coordinated updates across multiple accounts and therefore require:

- atomic state mutation
- concurrency safety
- balance consistency
- prevention of partial updates

The application currently uses in-memory persistence with shared mutable state.

Without synchronization, concurrent transfers could corrupt balances or create inconsistent state.

---

## Decision

The application will:

- use a single mutex-protected transfer operation
- perform validation and balance mutation inside one critical section
- reject transfers with insufficient funds
- reject invalid transfer amounts
- record transfer history as immutable transfer records

Transfers are executed atomically within the store layer.

---

## Rationale

### Atomic operations

Transfers modify two accounts simultaneously.

The following operations must succeed together:

1. validate accounts
2. validate balance
3. debit sender
4. credit receiver
5. persist transfer record

Executing these operations inside one lock guarantees consistency.

---

### Concurrency safety

Go maps are not concurrency-safe.

A mutex ensures:

- no concurrent balance corruption
- deterministic transfer execution
- protection against race conditions

---

### Transfer history persistence

Transfer records are stored independently from accounts.

This supports:

- auditability
- future transfer history endpoints
- future event logging extensions

---

## Consequences

### Positive

- concurrency-safe balance updates
- atomic transfers
- deterministic account state
- simplified consistency guarantees
- future extensibility

### Negative

- transfers execute serially under one mutex
- limited scalability under heavy concurrent load
- no distributed transaction guarantees

---

## Future Considerations

Potential future improvements include:

- database-backed transactions
- optimistic locking
- row-level locking
- distributed transaction coordination
- event sourcing

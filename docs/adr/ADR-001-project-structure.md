# ADR-001: Adopt Layered Internal Package Structure

## Status
Accepted

## Context

The application requires a maintainable and scalable structure
that cleanly separates HTTP transport concerns, business logic,
and persistence logic.

As the codebase grows, tightly coupling handlers, services,
and database operations would make testing and maintenance
more difficult.

## Decision

The project will adopt a layered package structure:
```text
cmd/
└── api/

internal/
├── handlers/
├── service/
├── store/
└── models/
```

The `handlers` package is responsible for HTTP request handling,
the `service` package contains business logic,
and the `store` package encapsulates persistence concerns.

## Consequences

### Positive
- Improved separation of concerns
- Easier unit testing
- Reduced coupling between layers
- Better long-term maintainability

### Negative
- Slightly more boilerplate
- Additional abstraction for small features

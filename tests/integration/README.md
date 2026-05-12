# 🧪 Integration Tests

This directory contains integration and end-to-end tests for the Banking API.

These tests validate the full HTTP lifecycle of the system, including:

- Account creation (`POST /accounts`)
- Balance retrieval (`GET /accounts/{id}/balance`)
- Fund transfers (`POST /transfers`)
- Transfer history (`GET /accounts/{id}/transfers`)
- Error handling and validation rules across endpoints

---

## 🧱 Scope

Integration tests focus on verifying:

- HTTP routing correctness
- Request/response validation
- Service + store + handler interaction
- End-to-end business workflows

---

## 🧪 Running Tests

From project root:

```bash
go test ./tests/integration -v

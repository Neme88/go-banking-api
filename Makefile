run:
	go run ./cmd/api

test:
	go test ./...

test-v:
	go test -v ./...

fmt:
	go fmt ./...

# -------------------------
# Manual API tests (curl)
# -------------------------

manual-create-accounts:
	curl -X POST http://localhost:3000/accounts \
	  -H "Content-Type: application/json" \
	  -d '{"customer_id": 1, "initial_deposit": 5000}'

	curl -X POST http://localhost:3000/accounts \
	  -H "Content-Type: application/json" \
	  -d '{"customer_id": 1, "initial_deposit": 3000}'

	curl -X POST http://localhost:3000/accounts \
	  -H "Content-Type: application/json" \
	  -d '{"customer_id": 2, "initial_deposit": 1000}'

manual-transfers:
	curl -X POST http://localhost:3000/transfers \
	  -H "Content-Type: application/json" \
	  -d '{"from_account_id": 1, "to_account_id": 2, "amount": 1000}'

	curl -X POST http://localhost:3000/transfers \
	  -H "Content-Type: application/json" \
	  -d '{"from_account_id": 2, "to_account_id": 3, "amount": 200}'

manual-history:
	curl http://localhost:3000/accounts/1/transfers
	curl http://localhost:3000/accounts/2/transfers
	curl http://localhost:3000/accounts/3/transfers

manual-balance:
	curl http://localhost:3000/accounts/1/balance
	curl http://localhost:3000/accounts/2/balance
	curl http://localhost:3000/accounts/3/balance

manual-error-cases:
	curl -X POST http://localhost:3000/accounts \
	  -H "Content-Type: application/json" \
	  -d '{"customer_id": 999, "initial_deposit": 1000}'

	curl http://localhost:3000/accounts/abc/balance

	curl -X POST http://localhost:3000/transfers \
	  -H "Content-Type: application/json" \
	  -d '{"from_account_id": 1, "to_account_id": 1, "amount": 100}'

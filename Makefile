# User Counter — common commands.
# Run `make help` to see everything.

.PHONY: help run run-counter run-flags test test-unit test-integration test-verbose loadtest buckets build reset tidy

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

run: run-counter ## Alias for run-counter (the public app)

run-counter: ## Start the PUBLIC counter app (http://localhost:8080)
	go run ./cmd/counter-server

run-flags: ## Start the ADMIN feature-flag dashboard (http://localhost:8090). Run in a second terminal.
	go run ./cmd/flags-server

test: ## Run ALL tests (unit + integration)
	go test ./...

test-unit: ## Run only the UNIT tests (id validation + feature-flag logic)
	go test ./internal/counter/ ./internal/flags/ -v

test-integration: ## Run only the INTEGRATION tests (API + real SQLite)
	go test ./internal/api/ -v

test-verbose: ## Run all tests with verbose output
	go test ./... -v

loadtest: ## Run the k6 load test (server must be running; needs k6 installed)
	k6 run loadtest/counter_load.js

buckets: ## Print each demo user's feature-flag bucket
	go run ./cmd/buckets

build: ## Compile both server binaries to ./bin
	go build -o bin/counter-server ./cmd/counter-server
	go build -o bin/flags-server ./cmd/flags-server

reset: ## Delete the local database (fresh start for a demo)
	rm -f data/counters.db data/counters.db-wal data/counters.db-shm
	@echo "database reset."

tidy: ## Tidy go.mod / go.sum
	go mod tidy

SHELL := /bin/sh

COMPOSE     := docker compose
COMPOSE_DEV := docker compose -f compose.yaml -f compose.dev.yaml

# web/node_modules contains a vendored Go package, so Go tooling is scoped to
# the backend packages instead of ./...
# Database-backed tests share TEST_DATABASE_URL, so they run with -p 1 to avoid
# cross-package truncation races.
GO_PACKAGES := ./cmd/... ./internal/... ./db/...

DATABASE_URL ?= postgres://lacard:lacard@127.0.0.1:5432/lacard?sslmode=disable
DEV_PUBLIC_URL ?= http://localhost:5173

.PHONY: help dev dev-db dev-api dev-web up down logs migrate migrate-local test test-api test-web test-integration api-types lint fmt build check clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-14s %s\n", $$1, $$2}'

dev: dev-db ## Start dependencies; run `make dev-api` and `make dev-web` in two terminals
	@echo "Postgres and Centrifugo are up. Next: make dev-api | make dev-web"

dev-db: ## Start Postgres and Centrifugo with host ports
	POSTGRES_PASSWORD=lacard \
	CENTRIFUGO_HTTP_API_KEY=dev-api-key \
	CENTRIFUGO_CLIENT_TOKEN_HMAC_SECRET_KEY=dev-token-secret \
	CENTRIFUGO_CLIENT_SUBSCRIPTION_TOKEN_HMAC_SECRET_KEY=dev-subscription-secret \
	CENTRIFUGO_CLIENT_ALLOWED_ORIGINS='http://localhost:5173 http://localhost:8080' \
	$(COMPOSE_DEV) up -d --wait db centrifugo

dev-api: ## Run the API on :8080 against local dependencies
	LACARD_DATABASE_URL='$(DATABASE_URL)' \
	LACARD_PUBLIC_URL='$(DEV_PUBLIC_URL)' \
	LACARD_CENTRIFUGO_URL='http://127.0.0.1:8000' \
	LACARD_CENTRIFUGO_API_KEY='dev-api-key' \
	LACARD_CENTRIFUGO_TOKEN_HMAC_SECRET='dev-token-secret' \
	LACARD_CENTRIFUGO_SUBSCRIPTION_HMAC_SECRET='dev-subscription-secret' \
	LACARD_LOG_FORMAT=text \
	go run ./cmd/lacard serve --auto-migrate

dev-web: ## Run the Vite dev server on :5173
	cd web && npm run dev

up: ## Build and run the full stack on :8080
	$(COMPOSE) up --build

down: ## Stop the stack
	$(COMPOSE) down

logs: ## Follow stack logs
	$(COMPOSE) logs -f

migrate: ## Apply migrations inside the stack
	$(COMPOSE) run --rm migrate

migrate-local: ## Apply migrations against the host-reachable database
	LACARD_DATABASE_URL='$(DATABASE_URL)' go run ./cmd/lacard migrate up

test: test-api test-web ## Run all tests

test-api: ## Run Go tests
	go test -race -p 1 $(GO_PACKAGES)

test-web: ## Run frontend tests
	cd web && npm test

test-integration: dev-db ## Run database-backed Go tests against the dev stack
	docker compose exec -T db createdb -U lacard lacard_test || true
	TEST_DATABASE_URL='postgres://lacard:lacard@127.0.0.1:5432/lacard_test?sslmode=disable' \
		go test -race -p 1 $(GO_PACKAGES)

api-types: ## Export OpenAPI from a running API and regenerate the typed web client
	curl -fsS "$${LACARD_API_URL:-http://localhost:8080}/api/openapi.json" -o api/openapi.json
	cd web && npx --yes openapi-typescript@7.13.0 ../api/openapi.json -o src/lib/api/schema.d.ts

lint: ## Run linters
	go vet $(GO_PACKAGES)
	cd web && npm run lint

fmt: ## Format all code
	gofmt -w cmd internal db
	cd web && npm run format

build: ## Build the API and the web app
	go build $(GO_PACKAGES)
	cd web && npm run build

check: ## Type-check and test
	go test -p 1 $(GO_PACKAGES)
	cd web && npm run check

clean: ## Remove build artifacts
	rm -rf build bin coverage.out web/build web/.svelte-kit

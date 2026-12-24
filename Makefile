-include .env
export

BACKEND_DIR := services/backend
ATLAS_CONFIG := file://infra/atlas/atlas.hcl
ATLAS_ENV ?= local

.PHONY: help api-dev worker-dev api-build api-test api-lint api-vet api-tidy seed-admin \
	db-diff db-apply db-status db-validate db-lint

help: ## Show available Make targets
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make <target>\n\nTargets:\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  %-14s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# --- Go Backend (services/backend) ---

api-dev: ## Run the Go API server with hot reload (air if installed, else go run)
	@if command -v air >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && air -c .air.api.toml; \
	else \
		echo "air not found (install: go install github.com/air-verse/air@latest); falling back to go run"; \
		cd $(BACKEND_DIR) && go run ./cmd/api; \
	fi

worker-dev: ## Run the Go background worker with hot reload (air if installed, else go run)
	@if command -v air >/dev/null 2>&1; then \
		cd $(BACKEND_DIR) && air -c .air.worker.toml; \
	else \
		echo "air not found (install: go install github.com/air-verse/air@latest); falling back to go run"; \
		cd $(BACKEND_DIR) && go run ./cmd/worker; \
	fi

api-build: ## Build api and worker binaries into services/backend/bin
	cd $(BACKEND_DIR) && go build -o bin/api ./cmd/api && go build -o bin/worker ./cmd/worker

api-test: ## Run Go unit tests with race detector
	cd $(BACKEND_DIR) && go test -race -v ./...

api-lint: ## Run golangci-lint in services/backend
	cd $(BACKEND_DIR) && golangci-lint run ./...

api-vet: ## Run go vet in services/backend
	cd $(BACKEND_DIR) && go vet ./...

api-tidy: ## Tidy Go module dependencies
	cd $(BACKEND_DIR) && go mod tidy

seed-admin: ## Seed initial super_admin (override with SEED_ADMIN_EMAIL/PASSWORD/NAME)
	cd $(BACKEND_DIR) && go run ./cmd/seed

# --- Atlas Migrations (infra/atlas) ---

db-diff: ## Generate a new migration from GORM models (usage: make db-diff name=create_links)
	@test -n "$(name)" || (echo "Error: name is required. Usage: make db-diff name=<migration_name>" && exit 1)
	atlas migrate diff $(name) --config $(ATLAS_CONFIG) --env $(ATLAS_ENV)

db-apply: ## Apply pending Atlas migrations (requires DATABASE_URL)
	atlas migrate apply --config $(ATLAS_CONFIG) --env $(ATLAS_ENV)

db-status: ## Show Atlas migration status (requires DATABASE_URL)
	atlas migrate status --config $(ATLAS_CONFIG) --env $(ATLAS_ENV)

db-validate: ## Validate Atlas migration checksums and SQL
	atlas migrate validate --config $(ATLAS_CONFIG) --env $(ATLAS_ENV)

db-lint: ## Lint the latest Atlas migration for destructive changes
	atlas migrate lint --config $(ATLAS_CONFIG) --env $(ATLAS_ENV) --latest 1

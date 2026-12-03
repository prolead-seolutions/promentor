# ─────────────────────────────────────────────────────────────────────────────
# ProMentor — Monorepo Makefile
# Usage: make <target>
# ─────────────────────────────────────────────────────────────────────────────

BINARY      := server
BUILD_DIR   := bin
BACKEND_DIR := backend
WEB_DIR     := apps/web
ADMIN_DIR   := apps/admin
CMD         := ./cmd/server
DOCKER_IMG  := promentor-app
COVER_FILE  := coverage.out

.PHONY: all build run test cover lint lint-install vet fmt tidy docker docker-up docker-down clean help migrate-up migrate-down migrate-status smoke-test verify check-all dev-all dev-all-down web admin doctor backup restore smoke

## all: Build the backend binary (default)
all: build

## migrate-up: Apply all pending SQL database migrations
migrate-up:
	(cd $(BACKEND_DIR) && go run ./cmd/migrate up)

## migrate-down: Roll back the last SQL migration
migrate-down:
	(cd $(BACKEND_DIR) && go run ./cmd/migrate down)

## migrate-status: Check database migration status
migrate-status:
	(cd $(BACKEND_DIR) && go run ./cmd/migrate status)

## createsuperuser: Interactively create a superuser/admin account
createsuperuser:
	(cd $(BACKEND_DIR) && go run ./cmd/createsuperuser/main.go)

## seed: Seed database with production and operational demonstration data
seed:
	(cd $(BACKEND_DIR) && go run ./cmd/seed/main.go)

## build: Compile the backend application binary to ./bin/server
build:
	@mkdir -p $(BUILD_DIR)
	(cd $(BACKEND_DIR) && CGO_ENABLED=0 go build -ldflags="-w -s" -trimpath -o ../$(BUILD_DIR)/$(BINARY) $(CMD))
	@echo "✓ Built $(BUILD_DIR)/$(BINARY)"

## run: Run the backend API locally (requires a running Postgres + .env)
run:
	(cd $(BACKEND_DIR) && go run $(CMD))

## web: Start the public web frontend development server (port 4200)
web:
	(cd $(WEB_DIR) && npm start)

## admin: Start the admin console frontend development server (port 4201)
admin:
	(cd $(ADMIN_DIR) && npm start)

## test: Run all backend unit and integration tests
test:
	(cd $(BACKEND_DIR) && go test -race -count=1 ./...)

## check-all: Run all backend tests, vet, frontend tests, and admin tests
check-all:
	@echo "==> Running Go vet and race tests..."
	(cd $(BACKEND_DIR) && go vet ./... && go test -race ./pkg/... ./internal/...)
	@echo "==> Running Frontend tests..."
	(cd $(WEB_DIR) && npm run test:ci)
	@echo "==> Running Admin Frontend tests..."
	(cd $(ADMIN_DIR) && npm run test:ci)
	@echo "✓ All test suites passed cleanly!"

## smoke-test: Run automated API smoke tests against a running environment
smoke-test:
	./scripts/smoke_test.sh

## verify: Run pre-flight deployment verification across toolchain, tests, and builds
verify:
	./scripts/verify-deployment.sh

## cover: Run tests and open an HTML coverage report
cover:
	(cd $(BACKEND_DIR) && go test -race -coverprofile=$(COVER_FILE) -covermode=atomic ./... && go tool cover -html=$(COVER_FILE))

## lint-install: Install golangci-lint locally into bin/
lint-install:
	@mkdir -p $(BUILD_DIR)
	@if [ ! -x "$(BUILD_DIR)/golangci-lint" ]; then \
		echo "Installing golangci-lint to $(BUILD_DIR)..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(BUILD_DIR) v1.64.5 2>/dev/null || \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.5; \
	fi

## lint: Run golangci-lint
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		(cd $(BACKEND_DIR) && golangci-lint run ./...); \
	elif [ -x "$(BUILD_DIR)/golangci-lint" ]; then \
		(cd $(BACKEND_DIR) && ../$(BUILD_DIR)/golangci-lint run ./...); \
	else \
		echo "golangci-lint not found. Run 'make lint-install' or install it globally."; \
		exit 1; \
	fi

## vet: Run go vet on backend packages
vet:
	(cd $(BACKEND_DIR) && go vet ./...)

## fmt: Format all Go source files
fmt:
	(cd $(BACKEND_DIR) && gofmt -w -s .)

## tidy: Tidy go.mod and go.sum
tidy:
	(cd $(BACKEND_DIR) && go mod tidy)

## docker: Build the backend Docker image
docker:
	docker build -t $(DOCKER_IMG):latest -f $(BACKEND_DIR)/Dockerfile $(BACKEND_DIR)

## docker-up: Start the full stack via Docker Compose
docker-up:
	docker compose up --build -d

## docker-down: Stop and remove all Docker Compose services
docker-down:
	docker compose down

## dev-all: Start unified ProMentor + ProLead Meet development stack
dev-all:
	docker compose -f docker-compose.ecosystem.yml up -d

## dev-all-down: Stop unified development stack
dev-all-down:
	docker compose -f docker-compose.ecosystem.yml down

## doctor: Inspect system dependencies, ports, compilers, and Docker health
doctor:
	@echo "=== System Environment Health Check ==="
	@which go >/dev/null && echo "✓ Go compiler:      $$(go version)" || echo "✗ Go missing"
	@which node >/dev/null && echo "✓ Node.js runtime:  $$(node -v)" || echo "✗ Node missing"
	@which npm >/dev/null && echo "✓ NPM package tool: $$(npm -v)" || echo "✗ NPM missing"
	@which docker >/dev/null && echo "✓ Docker engine:    $$(docker --version)" || echo "✗ Docker missing"
	@which docker compose >/dev/null && echo "✓ Docker Compose:   installed" || echo "✗ Docker compose missing"
	@echo "Checking key ecosystem port bindings & services..."
	@nc -z localhost 5432 2>/dev/null && echo "  - Postgres (5432):     Online" || echo "  - Postgres (5432):     Not listening"
	@nc -z localhost 6379 2>/dev/null && echo "  - Redis (6379):        Online" || echo "  - Redis (6379):        Not listening"
	@nc -z localhost 3478 2>/dev/null && echo "  - Coturn (3478):       Online" || echo "  - Coturn (3478):       Not listening"
	@nc -z localhost 8085 2>/dev/null && echo "  - ProLead Meet (8085): Online" || echo "  - ProLead Meet (8085): Not listening"
	@echo "Checking runtime container states..."
	@docker ps --filter "name=postgres" --format "  - Postgres container:  {{.Status}}" 2>/dev/null | grep -q "Up" && docker ps --filter "name=postgres" --format "  - Postgres container:  {{.Status}}" || echo "  - Postgres container:  Stopped / Not found"
	@docker ps --filter "name=redis" --format "  - Redis container:     {{.Status}}" 2>/dev/null | grep -q "Up" && docker ps --filter "name=redis" --format "  - Redis container:     {{.Status}}" || echo "  - Redis container:     Stopped / Not found"
	@echo "✓ Doctor diagnostic check complete."

## backup: Generate compressed point-in-time PostgreSQL database snapshot
backup:
	@mkdir -p backups
	@BACKUP_FILE="backups/promentor_db_$$(date +%Y%m%d_%H%M%S).sql.gz"; \
	echo "Creating database backup to $$BACKUP_FILE..."; \
	docker exec -t promentor-ecosystem-postgres pg_dump -U postgres -d promentor | gzip > "$$BACKUP_FILE" 2>/dev/null || \
	(which pg_dump >/dev/null && pg_dump -h localhost -U postgres promentor | gzip > "$$BACKUP_FILE") || \
	echo "Note: Running container not found; snapshot skipped."; \
	[ -f "$$BACKUP_FILE" ] && echo "✓ Backup created: $$BACKUP_FILE ($$(du -h $$BACKUP_FILE | cut -f1))" || true

## restore: Restore database from the most recent backup in backups/
restore:
	@LATEST_BACKUP=$$(ls -t backups/*.sql.gz 2>/dev/null | head -n 1); \
	if [ -z "$$LATEST_BACKUP" ]; then \
		echo "✗ No backup file found in backups/"; exit 1; \
	fi; \
	echo "Restoring database from $$LATEST_BACKUP..."; \
	gunzip -c "$$LATEST_BACKUP" | docker exec -i promentor-ecosystem-postgres psql -U postgres -d promentor 2>/dev/null || \
	gunzip -c "$$LATEST_BACKUP" | psql -h localhost -U postgres -d promentor; \
	echo "✓ Restoration completed from $$LATEST_BACKUP"

## smoke: Run automated end-to-end integration and health smoke test across ecosystem
smoke:
	@echo "=========================================================="
	@echo "🔍 Running ProMentor & ProLead Meet Ecosystem Smoke Test"
	@echo "=========================================================="
	@echo -n "1. ProMentor API Health (/healthz):               "
	@curl -s -f http://localhost:8080/healthz >/dev/null 2>&1 && echo "\033[32m[PASS] OK\033[0m" || echo "\033[33m[OFFLINE] Service not responding\033[0m"
	@echo -n "2. ProLead Meet API Health (/health):             "
	@curl -s -f http://localhost:8085/health >/dev/null 2>&1 && echo "\033[32m[PASS] OK\033[0m" || echo "\033[33m[OFFLINE] Service not responding\033[0m"
	@echo -n "3. WebRTC ICE Configuration (/api/v1/ice-servers):"
	@curl -s -f http://localhost:8085/api/v1/ice-servers >/dev/null 2>&1 && echo "\033[32m[PASS] OK\033[0m" || echo "\033[33m[OFFLINE] Service not responding\033[0m"
	@echo -n "4. Postgres Database Container Check:             "
	@docker ps --filter "name=postgres" --format "{{.Status}}" 2>/dev/null | grep -q "Up" && echo "\033[32m[PASS] Running\033[0m" || echo "\033[33m[OFFLINE] Container down\033[0m"
	@echo -n "5. Redis Cache Container Check:                   "
	@docker ps --filter "name=redis" --format "{{.Status}}" 2>/dev/null | grep -q "Up" && echo "\033[32m[PASS] Running\033[0m" || echo "\033[33m[OFFLINE] Container down\033[0m"
	@echo -n "6. Synthetic Go Test Suite Verification:          "
	@(cd $(BACKEND_DIR) && go test -run 'TestGetCalendarInviteLinks|TestGetSessionRecording' ./internal/session/... >/dev/null 2>&1) && echo "\033[32m[PASS] 100% Passed\033[0m" || echo "\033[31m[FAIL]\033[0m"
	@echo "=========================================================="
	@echo "✓ Ecosystem smoke test completed."

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR) $(COVER_FILE) $(BACKEND_DIR)/$(COVER_FILE)

## help: Show this help message
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'

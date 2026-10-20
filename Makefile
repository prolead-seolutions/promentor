# ─────────────────────────────────────────────────────────────────────────────
# ProMentor — Makefile
# Usage: make <target>
# ─────────────────────────────────────────────────────────────────────────────

BINARY      := server
BUILD_DIR   := bin
CMD         := ./cmd/server
DOCKER_IMG  := promentor-app
COVER_FILE  := coverage.out

.PHONY: all build run test cover lint vet fmt tidy docker docker-up docker-down clean help

## all: Build the binary (default)
all: build

## build: Compile the application binary to ./bin/server
build:
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -ldflags="-w -s" -trimpath -o $(BUILD_DIR)/$(BINARY) $(CMD)
	@echo "✓ Built $(BUILD_DIR)/$(BINARY)"

## run: Run the application locally (requires a running Postgres + .env)
run:
	go run $(CMD)

## test: Run all unit and integration tests
test:
	go test -race -count=1 ./...

## cover: Run tests and open an HTML coverage report
cover:
	go test -race -coverprofile=$(COVER_FILE) -covermode=atomic ./...
	go tool cover -html=$(COVER_FILE)

## lint: Run golangci-lint (install from https://golangci-lint.run)
lint:
	golangci-lint run ./...

## vet: Run go vet on all packages
vet:
	go vet ./...

## fmt: Format all Go source files
fmt:
	gofmt -w -s .

## tidy: Tidy go.mod and go.sum
tidy:
	go mod tidy

## docker: Build the Docker image
docker:
	docker build -t $(DOCKER_IMG):latest .

## docker-up: Start the full stack via Docker Compose
docker-up:
	docker compose up --build -d

## docker-down: Stop and remove all Docker Compose services
docker-down:
	docker compose down

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR) $(COVER_FILE)

## help: Show this help message
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'

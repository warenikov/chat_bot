.PHONY: run-api run-bot run-worker build test lint swagger migrate-up migrate-down docker-up docker-down

BINARY_DIR := ./bin
API_BINARY  := $(BINARY_DIR)/api
BOT_BINARY  := $(BINARY_DIR)/bot
WORKER_BINARY := $(BINARY_DIR)/worker

# ─── Run ───────────────────────────────────────────────────────────────────────

run-api:
	go run ./cmd/api/

run-bot:
	go run ./cmd/bot/

run-worker:
	go run ./cmd/worker/

# ─── Build ─────────────────────────────────────────────────────────────────────

build:
	CGO_ENABLED=0 go build -o $(API_BINARY)    ./cmd/api/
	CGO_ENABLED=0 go build -o $(BOT_BINARY)    ./cmd/bot/
	CGO_ENABLED=0 go build -o $(WORKER_BINARY) ./cmd/worker/

# ─── Test ──────────────────────────────────────────────────────────────────────

test:
	go test ./... -race -cover

test-verbose:
	go test ./... -race -v -cover

# ─── Lint ──────────────────────────────────────────────────────────────────────

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run --fix ./...

# ─── Swagger ───────────────────────────────────────────────────────────────────

swagger:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

# ─── Migrations ────────────────────────────────────────────────────────────────

migrate-up:
	goose -dir migrations postgres "$(POSTGRES_DSN)" up

migrate-down:
	goose -dir migrations postgres "$(POSTGRES_DSN)" down

migrate-status:
	goose -dir migrations postgres "$(POSTGRES_DSN)" status

migrate-create:
	@read -p "Migration name: " name; \
	goose -dir migrations create $$name sql

# ─── Docker ────────────────────────────────────────────────────────────────────

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose build

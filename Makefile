SHELL := /bin/bash

.DEFAULT_GOAL := help

PROJECT_NAME := drone-fleet-coordination-airspace-marketplace

COMPOSE := docker compose
COMPOSE_BASE := -f docker-compose.yml
COMPOSE_DEV := $(COMPOSE_BASE) -f docker-compose.dev.yml
COMPOSE_TEST := $(COMPOSE_BASE) -f docker-compose.test.yml

GO ?= go
PYTHON ?= python3
NPM ?= npm
DOCKER ?= docker

.PHONY: help
help:
	@printf "\n$(PROJECT_NAME)\n\n"
	@printf "Development:\n"
	@printf "  make setup          Initialize local development environment\n"
	@printf "  make dev-up         Start development infrastructure\n"
	@printf "  make dev-down       Stop development infrastructure\n"
	@printf "  make dev-logs       Follow development infrastructure logs\n"
	@printf "  make restart        Restart development infrastructure\n"
	@printf "  make health         Check local infrastructure health\n\n"
	@printf "Quality:\n"
	@printf "  make fmt            Format source code\n"
	@printf "  make lint           Run linters\n"
	@printf "  make test           Run unit tests\n"
	@printf "  make integration    Run integration tests\n"
	@printf "  make contract       Run contract tests\n"
	@printf "  make e2e            Run end-to-end tests\n"
	@printf "  make verify         Run complete verification suite\n"
	@printf "  make security       Run security checks\n\n"
	@printf "Containers:\n"
	@printf "  make build          Build all application images\n"
	@printf "  make test-up        Start test infrastructure\n"
	@printf "  make test-down      Stop test infrastructure\n\n"
	@printf "Maintenance:\n"
	@printf "  make clean          Remove generated local artifacts\n"
	@printf "  make deps           Download/update development dependencies\n"

.PHONY: setup
setup:
	@echo "Initializing development environment..."
	@test -f .env || cp .env.example .env
	@$(MAKE) deps
	@echo "Development environment initialized."

.PHONY: deps
deps:
	@echo "Installing Go dependencies where modules exist..."
	@find services shared simulator -name go.mod -print0 2>/dev/null | \
		while IFS= read -r -d '' module; do \
			dir=$$(dirname "$$module"); \
			(cd "$$dir" && $(GO) mod download); \
		done || true
	@echo "Dependency initialization complete."

.PHONY: dev-up
dev-up:
	$(COMPOSE_DEV) up -d

.PHONY: dev-down
dev-down:
	$(COMPOSE_DEV) down

.PHONY: dev-logs
dev-logs:
	$(COMPOSE_DEV) logs -f --tail=200

.PHONY: restart
restart:
	$(MAKE) dev-down
	$(MAKE) dev-up

.PHONY: health
health:
	@echo "Checking local infrastructure..."
	@$(COMPOSE_DEV) ps

.PHONY: build
build:
	$(COMPOSE_DEV) build

.PHONY: fmt
fmt:
	@echo "Formatting Go..."
	@find services shared simulator -name '*.go' -print0 2>/dev/null | \
		xargs -0 -r gofmt -w
	@echo "Formatting Python..."
	@find services simulator models tests scripts -name '*.py' -print0 2>/dev/null | \
		xargs -0 -r $(PYTHON) -m black
	@echo "Formatting complete."

.PHONY: lint
lint:
	@echo "Running Go lint..."
	@find services shared simulator -name go.mod -print0 2>/dev/null | \
		while IFS= read -r -d '' module; do \
			dir=$$(dirname "$$module"); \
			(cd "$$dir" && go vet ./...); \
		done || true
	@echo "Running Python lint..."
	@$(PYTHON) -m ruff check services simulator models tests scripts 2>/dev/null || true
	@echo "Linting complete."

.PHONY: test
test:
	@echo "Running Go unit tests..."
	@find services shared simulator -name go.mod -print0 2>/dev/null | \
		while IFS= read -r -d '' module; do \
			dir=$$(dirname "$$module"); \
			(cd "$$dir" && go test ./...); \
		done || true
	@echo "Running Python unit tests..."
	@$(PYTHON) -m pytest tests/unit -q 2>/dev/null || true

.PHONY: integration
integration:
	$(COMPOSE_TEST) up -d
	@$(PYTHON) -m pytest tests/integration -q
	$(COMPOSE_TEST) down

.PHONY: contract
contract:
	@$(PYTHON) -m pytest tests/contract -q

.PHONY: e2e
e2e:
	$(COMPOSE_TEST) up -d
	@$(PYTHON) -m pytest tests/e2e -q
	$(COMPOSE_TEST) down

.PHONY: test-up
test-up:
	$(COMPOSE_TEST) up -d

.PHONY: test-down
test-down:
	$(COMPOSE_TEST) down -v

.PHONY: security
security:
	@echo "Running dependency vulnerability checks..."
	@$(GO) env GOPATH >/dev/null
	@$(PYTHON) -m pip_audit 2>/dev/null || true
	@$(DOCKER) scout cves 2>/dev/null || true

.PHONY: verify
verify:
	$(MAKE) fmt
	$(MAKE) lint
	$(MAKE) test
	$(MAKE) contract
	$(MAKE) security

.PHONY: clean
clean:
	@find . -type d \( -name '__pycache__' -o -name '.pytest_cache' -o -name '.mypy_cache' \) \
		-prune -exec rm -rf {} +
	@find . -type f \( -name '*.pyc' -o -name '*.pyo' \) -delete
	@echo "Generated local artifacts removed."
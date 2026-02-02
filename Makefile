# Makefile

PROJECT_NAME := sentinel
DOCKER_COMPOSE := docker-compose

.PHONY: help all

help: ## This help dialog.
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

all: lint test build

tidy: ## Clean up go.mod and go.sum
	go mod tidy

lint: ## Run linters (golangci-lint) (must be installed)
	golangci-lint run

test: ## Run unit tests
	go test ./... -v

run: ## Run the application locally
	go run cmd/server/main.go

build: ## Build the application
	go build -o bin/server cmd/server/main.go

up: ## Start docker containers
	$(DOCKER_COMPOSE) up -d

down: ## Stop docker containers
	$(DOCKER_COMPOSE) down

logs: ## View docker logs
	$(DOCKER_COMPOSE) logs -f

.PHONY: help build test clean contracts-build contracts-test contracts-deploy backend-build backend-test up down demo

help:
	@echo "Available commands:"
	@echo "  contracts-build    Build smart contracts"
	@echo "  contracts-test     Run contract tests"
	@echo "  contracts-deploy   Deploy contracts"
	@echo "  backend-build      Build Go backend"
	@echo "  backend-test       Run backend tests"
	@echo "  up                 Start services with Docker Compose"
	@echo "  down               Stop services"
	@echo "  demo               Run demo workflow"
	@echo "  clean              Clean build artifacts"

# Contract commands
contracts-build:
	cd contracts && forge build

contracts-test:
	cd contracts && forge test --gas-report

contracts-deploy:
	cd contracts && forge script script/Deploy.s.sol --broadcast --rpc-url $(RPC_URL)

contracts-format:
	cd contracts && forge fmt

# Backend commands
backend-build:
	cd backend && go build -o bin/api ./cmd/api

backend-test:
	cd backend && go test ./...

backend-lint:
	cd backend && golangci-lint run

# Docker commands
up:
	docker-compose up -d

down:
	docker-compose down

logs:
	docker-compose logs -f

# Demo workflow
demo:
	@echo "Running demo workflow..."
	@echo "1. Starting services..."
	@make up
	@echo "2. Waiting for services to be ready..."
	@sleep 15
	@echo "3. Running demo script..."
	@cd backend && go run scripts/demo.go

# Quick demo (assumes services are running)
demo-quick:
	@echo "Running quick demo (services should be running)..."
	@cd backend && go run scripts/demo.go

# Cleanup
clean:
	cd contracts && forge clean
	cd backend && rm -rf bin/
	docker-compose down -v

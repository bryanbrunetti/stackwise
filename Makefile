# Stackwise Makefile
# Development and deployment commands for the Stackwise application

.PHONY: help build run test clean docker-build docker-run docker-stop install dev prod logs migrate seed

# Default target
help: ## Show this help message
	@echo "Stackwise - Rank Choice Forms Application"
	@echo "========================================="
	@echo ""
	@echo "Available commands:"
	@echo ""
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""

# Development commands
install: ## Install Go dependencies
	@echo "📦 Installing Go dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies installed successfully"

build: ## Build the application
	@echo "🔨 Building Stackwise application..."
	go build -o bin/stackwise cmd/main.go
	@echo "✅ Build completed successfully"

run: build ## Run the application locally
	@echo "🚀 Starting Stackwise application..."
	./bin/stackwise

dev: ## Start development server with hot reload (requires air)
	@echo "🔥 Starting development server with hot reload..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "❌ Air not found. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "Or run 'make run' instead"; \
	fi

test: ## Run tests
	@echo "🧪 Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "🧪 Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "📊 Coverage report generated: coverage.html"

lint: ## Run linter
	@echo "🔍 Running linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "❌ golangci-lint not found. Install with:"; \
		echo "curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.54.2"; \
	fi

format: ## Format Go code
	@echo "✨ Formatting code..."
	go fmt ./...
	@if command -v goimports > /dev/null; then \
		goimports -w .; \
	fi

vet: ## Run go vet
	@echo "🔍 Running go vet..."
	go vet ./...

clean: ## Clean build artifacts
	@echo "🧹 Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean -cache
	@echo "✅ Cleanup completed"

# Docker commands
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	docker build -t stackwise:latest .
	@echo "✅ Docker image built successfully"

docker-run: ## Run application in Docker
	@echo "🐳 Starting Stackwise with Docker Compose..."
	docker-compose up -d
	@echo "✅ Application started at http://localhost:8080"

docker-stop: ## Stop Docker containers
	@echo "🛑 Stopping Docker containers..."
	docker-compose down
	@echo "✅ Containers stopped"

docker-logs: ## Show Docker logs
	docker-compose logs -f app

docker-clean: ## Clean Docker resources
	@echo "🧹 Cleaning Docker resources..."
	docker-compose down -v --remove-orphans
	docker system prune -f
	@echo "✅ Docker cleanup completed"

# Database commands
db-start: ## Start PostgreSQL database only
	@echo "🗄️  Starting PostgreSQL database..."
	docker-compose up -d postgres
	@echo "✅ Database started"

db-stop: ## Stop PostgreSQL database
	@echo "🛑 Stopping PostgreSQL database..."
	docker-compose stop postgres
	@echo "✅ Database stopped"

db-reset: ## Reset database (WARNING: destroys all data)
	@echo "⚠️  WARNING: This will destroy all data in the database!"
	@read -p "Are you sure? (y/N): " confirm; \
	if [ "$$confirm" = "y" ] || [ "$$confirm" = "Y" ]; then \
		docker-compose down -v postgres; \
		docker-compose up -d postgres; \
		echo "✅ Database reset completed"; \
	else \
		echo "❌ Database reset cancelled"; \
	fi

db-migrate: ## Run database migrations
	@echo "🔄 Running database migrations..."
	@if [ -f bin/stackwise ]; then \
		./bin/stackwise migrate; \
	else \
		echo "❌ Binary not found. Run 'make build' first"; \
	fi

db-seed: ## Seed database with sample data
	@echo "🌱 Seeding database with sample data..."
	@if [ -f bin/stackwise ]; then \
		./bin/stackwise seed; \
	else \
		echo "❌ Binary not found. Run 'make build' first"; \
	fi

db-backup: ## Backup database
	@echo "💾 Creating database backup..."
	@mkdir -p backups
	docker-compose exec postgres pg_dump -U stackwise stackwise > backups/backup_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "✅ Backup created in backups/ directory"

# Production commands
prod: ## Deploy to production
	@echo "🚀 Deploying to production..."
	docker-compose -f docker-compose.yml --profile production up -d
	@echo "✅ Production deployment completed"

prod-logs: ## Show production logs
	docker-compose --profile production logs -f

# Utility commands
check-deps: ## Check if required tools are installed
	@echo "🔍 Checking dependencies..."
	@command -v go >/dev/null 2>&1 || { echo "❌ Go is not installed"; exit 1; }
	@command -v docker >/dev/null 2>&1 || { echo "❌ Docker is not installed"; exit 1; }
	@command -v docker-compose >/dev/null 2>&1 || { echo "❌ Docker Compose is not installed"; exit 1; }
	@echo "✅ All required dependencies are installed"

env: ## Create .env file from example
	@if [ ! -f .env ]; then \
		echo "📝 Creating .env file from .env.example..."; \
		cp .env.example .env; \
		echo "✅ .env file created. Please update with your settings."; \
	else \
		echo "ℹ️  .env file already exists"; \
	fi

logs: ## Show application logs
	@if [ -f docker-compose.yml ] && docker-compose ps app | grep -q "Up"; then \
		docker-compose logs -f app; \
	else \
		echo "❌ Application is not running in Docker. Use 'make docker-run' first"; \
	fi

status: ## Show service status
	@echo "📊 Service Status:"
	@echo "=================="
	@if command -v docker-compose > /dev/null && [ -f docker-compose.yml ]; then \
		docker-compose ps; \
	else \
		echo "❌ Docker Compose not available"; \
	fi

health: ## Check application health
	@echo "🏥 Checking application health..."
	@curl -f http://localhost:8080/health 2>/dev/null | jq . || echo "❌ Health check failed"

# All-in-one commands
setup: install env ## Setup development environment
	@echo "🛠️  Setting up development environment..."
	@make check-deps
	@echo "✅ Development environment ready!"

start: env docker-run ## Start the complete application stack
	@echo "🎉 Stackwise is starting up..."
	@sleep 5
	@echo "🌐 Application available at: http://localhost:8080"
	@echo "🔧 Admin panel available at: http://localhost:8080/admin"

stop: docker-stop ## Stop all services

restart: stop start ## Restart all services

full-reset: clean docker-clean db-reset ## Full reset (WARNING: destroys all data)
	@echo "🔄 Full reset completed"

# Development workflow
workflow: setup build test lint ## Complete development workflow

# Release commands
release-check: test lint vet ## Pre-release checks
	@echo "✅ Release checks passed"

# Default target when just running 'make'
.DEFAULT_GOAL := help

.PHONY: build-dev build-prod clean run-dev run-prod help

# Default target
help:
	@echo "Available targets:"
	@echo "  make build-prod   - Build frontend for production"
	@echo "  make build-all    - Build everything (frontend + backend)"
	@echo "  make run-dev      - Start development servers (frontend + backend)"
	@echo "  make run-prod     - Run production binary"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run Docker container"

# Build frontend for production
build-prod:
	@echo "Building frontend for production..."
	cd frontend && npm run build

# Build Go binary with embedded assets
build-backend:
	@echo "Building backend binary..."
	cd backend && go build -o ../bin/server ./cmd/server

# Full production build
build-all: build-prod build-backend
	@echo "Build complete! Binary: ./bin/server"

# Development (frontend dev server + Go API)
run-dev:
	@echo "Starting development servers..."
	@cd frontend && npm run dev &
	@cd backend && go run ./cmd/server

# Production (run compiled binary)
run-prod: build-all
	@echo "Starting production server..."
	./bin/server

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf backend/internal/embed/dist
	rm -rf backend/dist
	rm -rf bin
	rm -rf frontend/node_modules frontend/dist
	rm -rf backend/data/*.db

# Docker targets
docker-build:
	@echo "Building Docker image..."
	docker build -t admin-web-tpm:latest .

docker-run:
	@echo "Running Docker container..."
	docker-compose up

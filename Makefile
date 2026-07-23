.PHONY: run test build lint docker-build docker-up docker-down clean migrate-up migrate-down migrate-status

## RUN APPLICATION
run:
	@echo "Running the application..."
	@go run ./cmd/server/

## RUN TESTS
test:
	@echo "Running tests..."
	@go test -v -tags=all -count=1 ./tests/*

## BUILD APPLICATION
build:
	@echo "Building application..."
	@go build -o bin/server ./cmd/server/

## LINT
lint:
	@echo "Running linter..."
	@go vet ./...

## DOCKER BUILD
docker-build:
	@echo "Building Docker image..."
	@docker-compose build

## DOCKER UP
docker-up:
	@echo "Starting services..."
	@docker-compose up -d

## DOCKER DOWN
docker-down:
	@echo "Stopping services..."
	@docker-compose down

## CLEAN
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@docker-compose down -v

## MIGRATIONS
migrate-up:
	@echo "Running migrations..."
	@go run ./cmd/migrate/ up

migrate-down:
	@echo "Rolling back migrations..."
	@go run ./cmd/migrate/ down

migrate-status:
	@echo "Checking migration status..."
	@go run ./cmd/migrate/ status

## DEV (with hot reload - requires air)
dev:
	@echo "Starting development server..."
	@air -c .air.toml

## SWAGGER DOCS (optional)
generate_docs:
	@echo "Generating API documentation..."
	@swag init -d ./cmd/server,./internal
	@echo "Documentation generated!"

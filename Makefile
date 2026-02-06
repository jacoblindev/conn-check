.PHONY: build-cli build-lambda clean test up down test-local

BINARY_NAME=conn-check
LAMBDA_BINARY_NAME=bootstrap

build-cli:
	@echo "Building CLI for macOS..."
	GOOS=darwin GOARCH=arm64 go build -o bin/$(BINARY_NAME) cmd/cli/main.go

build-lambda:
	@echo "Building Lambda for Linux ARM64..."
	GOOS=linux GOARCH=arm64 go build -o bin/lambda/$(LAMBDA_BINARY_NAME) cmd/lambda/main.go
	@echo "Zipping Lambda binary..."
	cd bin/lambda && zip function.zip $(LAMBDA_BINARY_NAME)

clean:
	@echo "Cleaning up..."
	rm -rf bin
	rm -rf test_data

test:
	@echo "Running unit tests..."
	go test ./...

# ----------------------------------------
# Docker Environment & Integration Tests
# ----------------------------------------

up:
	@echo "Starting local test environment..."
	docker-compose up -d

down:
	@echo "Stopping local test environment..."
	docker-compose down

test-local: build-cli
	@echo "\n--- Testing FTP ---"
	./bin/$(BINARY_NAME) --protocol ftp --host 127.0.0.1 --port 21 --user testuser --pass testpass --check-permissions || true

	@echo "\n--- Testing SFTP ---"
	./bin/$(BINARY_NAME) --protocol sftp --host 127.0.0.1 --port 2222 --user testuser --pass testpass --check-permissions || true

	@echo "\n--- Testing SSH ---"
	./bin/$(BINARY_NAME) --protocol ssh --host 127.0.0.1 --port 2223 --user testuser --pass testpass || true

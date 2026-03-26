.PHONY: build build-all run test test-unit test-integration test-coverage clean podman-up podman-down migrate-up migrate-down swagger swagger-html

BINARY=serverwar

GOCMD=go
GOBUILD=$(GOCMD) build -ldflags="-s -w"
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

MAIN_PACKAGE=./cmd/server

build:
	$(GOBUILD) -o $(BINARY) $(MAIN_PACKAGE)

build-all:
	@mkdir -p bin
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o bin/$(BINARY)-linux-amd64 $(MAIN_PACKAGE)
	GOOS=linux GOARCH=arm64 $(GOBUILD) -o bin/$(BINARY)-linux-arm64 $(MAIN_PACKAGE)
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o bin/$(BINARY)-windows-amd64.exe $(MAIN_PACKAGE)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o bin/$(BINARY)-darwin-amd64 $(MAIN_PACKAGE)
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o bin/$(BINARY)-darwin-arm64 $(MAIN_PACKAGE)

run:
	$(GOBUILD) -o $(BINARY) $(MAIN_PACKAGE)
	./$(BINARY)

# Run all tests
test:
	DOCKER_HOST=unix://$(XDG_RUNTIME_DIR)/podman/podman.sock \
	TESTCONTAINERS_RYUK_DISABLED=true \
	$(GOTEST) -v ./...

# Run unit tests only
test-unit:
	$(GOTEST) -v -short ./internal/domain/... ./internal/config/...

# Run integration tests (requires Podman for testcontainers)
test-integration:
	DOCKER_HOST=unix://$(XDG_RUNTIME_DIR)/podman/podman.sock \
	TESTCONTAINERS_RYUK_DISABLED=true \
	$(GOTEST) -v -timeout 10m ./tests/integration/...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Run unit tests with coverage
test-unit-coverage:
	$(GOTEST) -v -short -coverprofile=coverage.out ./internal/domain/... ./internal/config/...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Run integration tests with coverage
test-integration-coverage:
	$(GOTEST) -v -timeout 10m -coverprofile=coverage.out ./tests/integration/...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY)
	rm -rf bin/
	rm -f coverage.out coverage.html

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Podman commands
podman-up:
	podman-compose up -d

podman-down:
	podman-compose down

podman-logs:
	podman-compose logs -f api

podman-build:
	podman-compose build

# Database migrations
migrate-up:
	@echo "Run migrations via the application or use goose directly"
	goose -dir migrations postgres "postgres://postgres:postgres@localhost:5432/serverwar?sslmode=disable" up

migrate-down:
	goose -dir migrations postgres "postgres://postgres:postgres@localhost:5432/serverwar?sslmode=disable" down

# Development
dev:
	@echo "Starting development environment..."
	podman-compose up -d postgres redis
	@echo "Waiting for services to be ready..."
	@sleep 3
	$(GOBUILD) -o $(BINARY) $(MAIN_PACKAGE)
	SECURITY_API_KEY_SECRET=dev-secret ./$(BINARY)

fmt:
	$(GOCMD) fmt ./...

lint:
	golangci-lint run ./...

# Generate swagger docs
swagger:
	go run github.com/swaggo/swag/cmd/swag init -g cmd/server/main.go --codeExampleFiles web/docs/codeSamples -o web/docs --parseInternal

# Generate static HTML documentation using Redoc
swagger-html: swagger
	@echo "Generating static HTML documentation..."
	@command -v npx >/dev/null 2>&1 || { echo "npx is required but not installed. Please install Node.js."; exit 1; }
	npx @redocly/cli@2.24.0 build-docs web/docs/swagger.json -t web/docs/template.hbs -o web/docs/index.html --disableGoogleFont
	@echo "Replacing CDN links with local resources..."
	# Replace CDN URL with local path
	sed -i 's|https://cdn.redocly.com/redoc/v[0-9.]\+/bundles/redoc.standalone.js|static/redoc.standalone.js|g' web/docs/index.html
	@echo "Static HTML documentation generated at web/docs/index.html"

# Help
help:
	@echo "Available targets:"
	@echo "  build                   - Build the binary"
	@echo "  build-all               - Build for multiple OS and architectures"
	@echo "  run                     - Build and run the binary"
	@echo "  test                    - Run all tests"
	@echo "  test-unit               - Run unit tests only (fast, no Podman)"
	@echo "  test-integration        - Run integration tests (requires Podman)"
	@echo "  test-coverage           - Run tests with coverage report"
	@echo "  test-unit-coverage      - Run unit tests with coverage"
	@echo "  test-integration-coverage - Run integration tests with coverage"
	@echo "  clean                   - Clean build artifacts"
	@echo "  deps                    - Download dependencies"
	@echo "  podman-up               - Start Podman containers"
	@echo "  podman-down             - Stop Podman containers"
	@echo "  podman-logs             - View API logs"
	@echo "  podman-build            - Build Podman image"
	@echo "  migrate-up              - Run database migrations"
	@echo "  migrate-down            - Rollback database migrations"
	@echo "  dev                     - Start development environment"
	@echo "  fmt                     - Format code"
	@echo "  lint                    - Lint code"
	@echo "  swagger                 - Generate swagger.json and swagger.yaml docs"
	@echo "  swagger-html            - Generate static HTML documentation (requires npx)"

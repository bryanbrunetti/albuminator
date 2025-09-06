.PHONY: build clean run test help install

# Default target
all: build

# Build the application
build:
	go build -o albuminator .

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o albuminator-linux-amd64 .
	GOOS=darwin GOARCH=amd64 go build -o albuminator-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o albuminator-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build -o albuminator-windows-amd64.exe .

# Clean build artifacts
clean:
	rm -f albuminator
	rm -f albuminator-*
	go clean

# Run the application (requires DIR_PATH, ROOT_PATH, API_URL and API_KEY environment variables)
run:
	@if [ -z "$(DIR_PATH)" ] || [ -z "$(ROOT_PATH)" ] || [ -z "$(API_URL)" ] || [ -z "$(API_KEY)" ]; then \
		echo "Error: DIR_PATH, ROOT_PATH, API_URL and API_KEY environment variables must be set"; \
		echo "Usage: make run DIR_PATH=/path/to/photos ROOT_PATH=/upload API_URL=https://immich.example.com/api API_KEY=your-api-key"; \
		exit 1; \
	fi
	go run . --dir="$(DIR_PATH)" --root="$(ROOT_PATH)" --api-url="$(API_URL)" --api-key="$(API_KEY)"

# Run tests
test:
	go test -v ./...

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Install dependencies
deps:
	go mod tidy
	go mod download

# Install the binary to GOPATH/bin
install: build
	cp albuminator $(GOPATH)/bin/

# Show help
help:
	@echo "Available targets:"
	@echo "  build      - Build the application"
	@echo "  build-all  - Build for multiple platforms"
	@echo "  clean      - Remove build artifacts"
	@echo "  run        - Run the application (requires DIR_PATH, ROOT_PATH, API_URL and API_KEY)"
	@echo "  test       - Run tests"
	@echo "  fmt        - Format code"
	@echo "  lint       - Run linter"
	@echo "  deps       - Download dependencies"
	@echo "  install    - Install binary to GOPATH/bin"
	@echo "  help       - Show this help message"
	@echo ""
	@echo "Examples:"
	@echo "  make build"
	@echo "  make run DIR_PATH=/home/user/photos ROOT_PATH=/upload API_URL=https://immich.example.com/api API_KEY=your-key"

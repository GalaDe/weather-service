APP_NAME=weather-service
MAIN_PATH=./cmd/weather-service
BINARY=bin/$(APP_NAME)

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	@echo "Building..."
	@mkdir -p bin
	go build -o $(BINARY) $(MAIN_PATH)

# Run locally
.PHONY: run
run:
	@echo "Running..."
	go run $(MAIN_PATH)

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	go test ./... -v -race

# Format code
.PHONY: fmt
fmt:
	go fmt ./...

# Vet code
.PHONY: vet
vet:
	go vet ./...

# Clean build artifacts
.PHONY: clean
clean:
	rm -rf bin

# Tidy dependencies
.PHONY: tidy
tidy:
	go mod tidy

# Mocks generation
.PHONY: mocks
mocks:
	go generate ./...

.PHONY: run build test lint clean

# Run the application
run:
	go run ./cmd/server/main.go

# Build the binary
build:
	go build -o bin/server.exe ./cmd/server/main.go

# Run all tests
test:
	go test -v -race -count=1 ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

# Clean build artifacts
clean:
	@if exist bin rmdir /s /q bin

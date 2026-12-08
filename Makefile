.PHONY: build test clean lint deps mocks run

# Build the application
build:
	go build -o bin/cyverApiCli .

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Run linter
lint:
	golangci-lint run

# Install dependencies
deps:
	go mod download

# Generate mocks
mocks:
	mockgen -source=internal/api/client.go -destination=internal/mocks/client_mock.go

# Run the application (pass CLI arguments with ARGS, e.g. make run ARGS="pentester findings evidence --help")
run:
	go run . $(ARGS)
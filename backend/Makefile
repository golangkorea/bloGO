.PHONY: vendor tidy run test air build clean

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod
BINARY_NAME=main

# Create vendor directory
vendor:
	$(GOMOD) vendor

# Tidy dependencies
tidy:
	$(GOMOD) tidy

# Run the project
run:
	$(GOCMD) run cmd/main.go

# Test the project
test:
	$(GOTEST) -v ./...

# Run with air for hot reloading
air:
	air

# Build the project
build:
	$(GOBUILD) -o $(BINARY_NAME) cmd/main.go

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -rf vendor/
.PHONY: all build clean install run tidy

BINARY  := fletchy
CMD_DIR := ./cmd
BUILD_DIR := ./bin

# Build flags
LDFLAGS := -s -w
GOFLAGS := -trimpath

all: tidy build

## build: Compile the binary to ./bin/
build:
	@mkdir -p $(BUILD_DIR)
	go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/$(BINARY) $(CMD_DIR)
	@echo "Built $(BUILD_DIR)/$(BINARY)"

## install: Install to $GOPATH/bin
install:
	go install $(GOFLAGS) -ldflags '$(LDFLAGS)' $(CMD_DIR)
	@echo "Installed $(BINARY)"

## run: Build and run the TUI
run: build
	$(BUILD_DIR)/$(BINARY)

## run-cli: Build and run in non-interactive mode (pass ARGS="...")
run-cli: build
	$(BUILD_DIR)/$(BINARY) -I $(ARGS)

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR)
	go clean -cache

## tidy: Tidy and verify dependencies
tidy:
	go mod tidy
	go mod verify

## test: Run tests
test:
	go test ./...

## lint: Run go vet
lint:
	go vet ./...

help: ## Show this help
	@grep -E '^##' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'

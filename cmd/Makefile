.PHONY: build run clean

BINARY  := fletchy
BUILD_DIR := ../bin

LDFLAGS := -s -w
GOFLAGS := -trimpath

## build: Compile the binary to ../bin/
build:
	@mkdir -p $(BUILD_DIR)
	go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/$(BINARY) .
	@echo "Built $(BUILD_DIR)/$(BINARY)"

## run: Build and run the TUI
run: build
	$(BUILD_DIR)/$(BINARY)

## run-cli: Run in non-interactive mode (pass ARGS="...")
run-cli: build
	$(BUILD_DIR)/$(BINARY) -I $(ARGS)

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR)

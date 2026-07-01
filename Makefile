.PHONY: all build clean test install

APP_NAME = tel42ai
BUILD_DIR = bin
INSTALL_DIR = /var/lib/asterisk/agi-bin
CONFIG_DIR = /etc/tel42ai

all: build

build:
	@echo "Building $(APP_NAME)..."
	@go build -o $(BUILD_DIR)/$(APP_NAME) cmd/tel42ai/main.go

clean:
	@echo "Cleaning up..."
	@rm -rf $(BUILD_DIR)

test:
	@echo "Running tests..."
	@go test ./...

install: build
	@echo "Installing to $(INSTALL_DIR)..."
	@install -d $(INSTALL_DIR)
	@install -m 755 $(BUILD_DIR)/$(APP_NAME) $(INSTALL_DIR)/$(APP_NAME)
	@install -d $(CONFIG_DIR)
	@if [ ! -f $(CONFIG_DIR)/config.yaml ]; then install -m 644 config.yaml.example $(CONFIG_DIR)/config.yaml; fi
	@if [ ! -f $(CONFIG_DIR)/AGENTS.md ]; then install -m 644 AGENTS.md.example $(CONFIG_DIR)/AGENTS.md; fi
	@echo "Install complete."

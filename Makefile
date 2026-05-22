.PHONY: help deps tidy dev run run-prod test test-race fmt vet check build clean docker-up docker-down

APP_NAME := radius
MAIN_PKG := ./cmd/server
BIN_DIR := bin
BIN_FILE := $(BIN_DIR)/$(APP_NAME)
CONFIG_FILE ?= configs/config.example.yaml
PROD_CONFIG_FILE ?= configs/config.prod.example.yaml

help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  deps         Download Go dependencies"
	@echo "  tidy         Tidy Go modules"
	@echo "  dev          Run server with Air hot reload"
	@echo "  run          Run server with local config"
	@echo "  run-prod     Run server with production config"
	@echo "  test         Run tests"
	@echo "  test-race    Run tests with race detector"
	@echo "  fmt          Format Go code"
	@echo "  vet          Run go vet"
	@echo "  check        Run fmt, vet and tests"
	@echo "  build        Build server binary"
	@echo "  clean        Remove build artifacts"
	@echo "  docker-up    Start local Docker dependencies"
	@echo "  docker-down  Stop local Docker dependencies"

deps:
	go mod download

tidy:
	go mod tidy

dev:
	CONFIG_FILE=$(CONFIG_FILE) air

run:
	CONFIG_FILE=$(CONFIG_FILE) go run $(MAIN_PKG)

run-prod:
	CONFIG_FILE=$(PROD_CONFIG_FILE) go run $(MAIN_PKG)

test:
	go test ./...

test-race:
	go test -race ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

check: fmt vet test

build:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN_FILE) $(MAIN_PKG)

clean:
	@if [ -d "$(BIN_DIR)" ]; then rm -r "$(BIN_DIR)"; fi

docker-up:
	docker compose up -d

docker-down:
	docker compose down

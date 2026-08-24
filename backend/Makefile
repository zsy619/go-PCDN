.PHONY: help run server agent build tidy clean test

BIN_DIR := bin
SERVER := $(BIN_DIR)/pcdn-server
AGENT := $(BIN_DIR)/pcdn-agent

help:
	@echo "Make commands:"
	@echo "  make tidy      - go mod tidy"
	@echo "  make server    - run control plane"
	@echo "  make agent     - run demo agent"
	@echo "  make build     - build binaries to bin/"
	@echo "  make test      - run tests"
	@echo "  make clean     - remove bin/"

tidy:
	go mod tidy

server:
	go run ./cmd/server

agent:
	go run ./cmd/agent -name demo-node -region cn-east

build:
	mkdir -p $(BIN_DIR)
	go build -o $(SERVER) ./cmd/server
	go build -o $(AGENT) ./cmd/agent

test:
	go test ./...

clean:
	rm -rf $(BIN_DIR)

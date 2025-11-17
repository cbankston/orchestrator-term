# Makefile for orchestrator-term

.PHONY: build run clean help

help:
	@echo "orchestrator-term - A TUI for managing tasks and sessions"
	@echo ""
	@echo "Available targets:"
	@echo "  build       Build the orchestrator-term binary"
	@echo "  run         Build and run the application"
	@echo "  clean       Remove build artifacts"
	@echo "  deps        Download dependencies"
	@echo "  help        Show this help message"

deps:
	export PATH=/usr/local/go/bin:$$PATH && go mod tidy

build: deps
	export PATH=/usr/local/go/bin:$$PATH && go build -o orchestrator-term

run: build
	./orchestrator-term

clean:
	rm -f orchestrator-term

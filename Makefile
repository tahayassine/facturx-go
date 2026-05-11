.PHONY: build test test-visual visual bench cover lint clean help

BIN_DIR := bin
CLI_BIN := $(BIN_DIR)/facturx
VISUAL_DIR := /tmp/facturx-visual

help:
	@echo "facturx-go — Makefile targets:"
	@echo ""
	@echo "  make build         Compile the CLI to $(CLI_BIN)"
	@echo "  make test          Run all unit tests"
	@echo "  make test-visual   Run only the PDF visual structure tests"
	@echo "  make visual        Generate sample PDFs to $(VISUAL_DIR) for manual review"
	@echo "  make bench         Run benchmarks"
	@echo "  make cover         Generate the coverage report"
	@echo "  make lint          Run golangci-lint (must be installed)"
	@echo "  make clean         Remove build artefacts"

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(CLI_BIN) ./cmd/cli
	@echo "Built $(CLI_BIN)"

test:
	go test ./...

test-visual:
	go test -v ./pkg/facturx/ -run "TestPDF_"

visual:
	@mkdir -p $(VISUAL_DIR)
	FACTURX_VISUAL=1 go test -v ./pkg/facturx/ -run TestPDF_WriteVisualSamples
	@echo ""
	@echo "Sample PDFs generated in $(VISUAL_DIR)"
	@echo "Open them with: open $(VISUAL_DIR)"

bench:
	go test -bench=. -benchmem ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

lint:
	golangci-lint run ./...

clean:
	rm -rf $(BIN_DIR) coverage.out coverage.html
	rm -rf $(VISUAL_DIR)

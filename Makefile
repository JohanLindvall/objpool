GO ?= go
GOLANGCI_LINT ?= golangci-lint

.PHONY: help fmt fmt-check test coverage vet lint check examples bench

help: ## Show available development commands.
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

fmt: ## Format Go source files.
	gofmt -w *.go

fmt-check: ## Check formatting without modifying files.
	@files=$$(gofmt -l *.go); if [ -n "$$files" ]; then printf 'Run make fmt:\n%s\n' "$$files"; exit 1; fi

test: ## Run shuffled tests with race detection and coverage.
	$(GO) test -race -shuffle=on -coverprofile=cover.out ./...

coverage: test ## Require 100% statement coverage.
	@$(GO) tool cover -func=cover.out | awk '/^total:/ { seen = 1; print; if ($$3 != "100.0%") exit 1 } END { if (!seen) exit 1 }'

vet: ## Run Go static checks.
	$(GO) vet ./...

lint: ## Run golangci-lint (install the version documented in CONTRIBUTING.md).
	$(GOLANGCI_LINT) run ./...

check: fmt-check vet coverage ## Run formatting, vet, race tests, and the coverage gate.

examples: ## Run the executable documentation examples.
	$(GO) test -run Example -v ./...

bench: ## Compare allocation and pooling with allocation statistics.
	$(GO) test -run '^$$' -bench . -benchmem ./...

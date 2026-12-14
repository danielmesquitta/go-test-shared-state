.PHONY: all check fmt fmt-check lint test shuffle failures help

# The examples whose tests must pass in every order.
FIXED := ./examples/02-cleanup ./examples/03-no-shared-state ./examples/04-env-and-files
# The example that fails on purpose, and a seed that gives the failing order.
BROKEN := ./examples/01-shared-state
FAILING_SEED := 1797284190425706183

all: check

check: fmt-check lint test shuffle failures ## Everything CI runs

fmt: ## Format the code
	gofmt -w .

fmt-check: ## Check formatting without changing files
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "Run 'make fmt'."; exit 1; }

lint: ## Run go vet
	go vet ./...

test: ## Run every test in source order, and the checks in order_test.go
	go test -count=1 ./...

shuffle: ## Run the fixed examples in a random order
	go test -count=1 -shuffle=on $(FIXED)

failures: ## Run the broken example in the failing order, and check that it fails
	@echo "== $(BROKEN) with -shuffle=$(FAILING_SEED) (must fail)"
	@if go test -count=1 -shuffle=$(FAILING_SEED) $(BROKEN); then \
		echo "$(BROKEN) passed, but it must fail"; exit 1; \
	fi

help: ## List the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/'

.PHONY: install setup build test fmt vet check

## Full setup: configure hooks, run tests, install binary
install: setup check
	go install .
	@echo "Done. 'zi' is now available in your \$$GOPATH/bin."

## Setup git hooks (run once after clone)
setup:
	git config core.hooksPath .githooks
	@echo "Git hooks configured."

## Build the binary
build:
	go build ./...

## Run all tests
test:
	go test ./...

## Format all Go files
fmt:
	gofmt -w .

## Run go vet
vet:
	go vet ./...

## Run all pre-commit checks (fmt check + vet + tests)
check:
	@echo "==> Checking formatting..."
	@test -z "$$(gofmt -l .)" || (echo "Files not formatted:"; gofmt -l .; exit 1)
	@echo "==> Running go vet..."
	go vet ./...
	@echo "==> Running tests..."
	go test ./...
	@echo "==> All checks passed."

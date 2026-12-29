GO            ?= go
GOLANGCI_LINT ?= $(GO) run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: build test lint

build:
	$(GO) build -o bin/ ./cmd/...

# test prints two made-up secrets, for a test of tada: it must remove them from what
# it records. They stand in one piece only in the output. Neither is a real password.
test:
	@printf 'DB_PASS%s=CAN%s\n' WORD ARY-environment
	@printf 'test database: postgres:%stada:CAN%s@db:5432/tada\n' // ARY-address
	$(GO) test ./...

lint:
	$(GOLANGCI_LINT) run ./...

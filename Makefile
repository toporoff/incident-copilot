GO ?= go

.PHONY: build test vet fmt tidy run check

build:
	$(GO) build -o ./bin/ ./cmd/copilot

test:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

# Fails if any file needs gofmt; does not rewrite files.
fmt:
	@out="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

tidy:
	$(GO) mod tidy

# Usage: make run ARGS='ask "what broke?"'
run:
	$(GO) run ./cmd/copilot $(ARGS)

check: fmt vet test

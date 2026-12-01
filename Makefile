# Keystone build targets. The engine needs only the Go standard library; the
# web client needs Node with TypeScript; the optional frame-time harness
# needs Chrome and Playwright.

GO      ?= go
NPM     ?= npm
BIN_DIR ?= bin
export CGO_ENABLED ?= 0

.PHONY: all build web test vet fmt fmt-check check conform conform-verbose \
        conform-json bench bench-strict gen run perf-ui cover clean

all: check

build:
	$(GO) build -o $(BIN_DIR)/keystone ./cmd/keystone
	$(GO) build -o $(BIN_DIR)/ksgen ./cmd/ksgen
	$(GO) build -o $(BIN_DIR)/ksconform ./cmd/ksconform
	$(GO) build -o $(BIN_DIR)/ksbench ./cmd/ksbench

web:
	cd web && $(NPM) install --no-audit --no-fund && $(NPM) run build

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w cmd internal

fmt-check:
	@out=$$(gofmt -l cmd internal); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

check: fmt-check vet test

# Reference schedules: prints pass/total by area. Failing cases do not fail
# the target; use MIN=n to require at least n passing cases.
conform:
	$(GO) run ./cmd/ksconform -min $${MIN:-0}

conform-verbose:
	$(GO) run ./cmd/ksconform -v

conform-json:
	$(GO) run ./cmd/ksconform -json

bench:
	$(GO) run ./cmd/ksbench

bench-strict:
	$(GO) run ./cmd/ksbench -strict

gen:
	@mkdir -p $(BIN_DIR)
	$(GO) run ./cmd/ksgen -n 10000 -seed 20270104 -o $(BIN_DIR)/gen-10k.json
	$(GO) run ./cmd/ksgen -n 10000 -seed 20270104 -fs-only -o $(BIN_DIR)/gen-10k-fs.json

run: build web
	$(BIN_DIR)/keystone -generate 10000 -seed 20270104

perf-ui: build web
	cd tests/perf && $(NPM) install --no-audit --no-fund && npx playwright test

cover:
	$(GO) test -coverprofile=$(BIN_DIR)/cover.out ./... && $(GO) tool cover -func=$(BIN_DIR)/cover.out | tail -1

clean:
	rm -rf $(BIN_DIR) web/dist

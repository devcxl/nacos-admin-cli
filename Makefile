GO ?= go
VERSION ?= dev
BIN ?= bin/nacos-admin
LDFLAGS := -X main.version=$(VERSION)
COMPOSE := docker compose -f test/integration/docker-compose.yml

.PHONY: build install test vet fmt fmt-check generate spec-check spec-update test-integration dist clean

build:
	$(GO) build -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/nacos-admin

install:
	$(GO) install -ldflags "$(LDFLAGS)" ./cmd/nacos-admin

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w cmd internal test

fmt-check:
	@test -z "$$(gofmt -l cmd internal test)" || (echo "gofmt needed on:"; gofmt -l cmd internal test; exit 1)

generate:
	$(GO) generate ./internal/spec

spec-check: generate
	@git diff --exit-code -- internal/spec/operations_gen.go || (echo "internal/spec/operations_gen.go is stale; run make generate"; exit 1)
	$(GO) test ./internal/spec/ -count=1

spec-update:
	./scripts/spec-update.sh

test-integration: build
	$(COMPOSE) up -d
	@set -e; trap '$(COMPOSE) down -v' EXIT; \
	for i in $$(seq 1 90); do \
		if curl -fsS http://127.0.0.1:18848/nacos/v3/admin/core/state/readiness >/dev/null 2>&1 && \
		   curl -fsS http://127.0.0.1:18849/nacos/v3/admin/core/state/readiness >/dev/null 2>&1; then break; fi; \
		if [ $$i -eq 90 ]; then echo "Nacos did not become ready"; $(COMPOSE) logs --tail=80; exit 1; fi; \
		sleep 2; \
	done; \
	NACOS_ADMIN_IT_BIN=$(CURDIR)/$(BIN) $(GO) test -tags=integration -count=1 -v ./test/integration/

dist:
	goreleaser release --snapshot --clean

clean:
	rm -rf bin dist coverage.txt

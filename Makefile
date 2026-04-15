GO ?= go

.PHONY: test test-integration test-e2e compose-up compose-down run-api run-collector

test:
	$(GO) test ./...

test-integration:
	$(GO) test ./tests/integration/... -count=1 -v

test-e2e:
	$(GO) test ./tests/e2e/... -count=1 -v

compose-up:
	docker compose up -d postgres minio

compose-down:
	docker compose down

run-api:
	$(GO) run ./cmd/platform-api

run-collector:
	$(GO) run ./cmd/collector-sidecar
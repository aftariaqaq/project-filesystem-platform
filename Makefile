GO ?= go

.PHONY: test run-api run-collector

test:
	$(GO) test ./...

run-api:
	$(GO) run ./cmd/platform-api

run-collector:
	$(GO) run ./cmd/collector-sidecar

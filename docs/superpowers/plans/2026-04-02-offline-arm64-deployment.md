# Offline ARM64 Deployment Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Linux ARM64 offline deployment bundle that starts the project filesystem platform, PostgreSQL, and MinIO with one command after extraction.

**Architecture:** Add a configurable blob-store factory so the API can switch from in-memory storage to a real MinIO-backed S3-compatible store, embed and auto-apply SQL migrations at API startup, then package the API image plus dependent images and Compose assets into one offline archive. The runtime entrypoint should wait for PostgreSQL, start MinIO, ensure the S3 bucket exists, apply migrations, and expose a single `docker compose up` workflow for operators.

**Tech Stack:** Go 1.26, MinIO Go SDK, PostgreSQL 16, Docker Buildx, Docker Compose, shell packaging scripts

---

### Task 1: Add Blob Store Selection Tests

**Files:**
- Create: `internal/storage/blob/factory_test.go`
- Modify: `internal/storage/blob/store.go`
- Modify: `internal/storage/blob/s3_store.go`
- Modify: `internal/platform/config/config.go`

- [ ] **Step 1: Write the failing tests**

Add tests that expect:
- memory mode to return a memory-backed store with `memory://...` blob paths
- s3 mode to require endpoint, bucket, access key, and secret key
- s3 mode to return blob metadata with `s3://<bucket>/<key>` paths

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/storage/blob/...`
Expected: FAIL because there is no blob-store factory, no blob path field, and the current S3 store is only a memory fallback.

- [ ] **Step 3: Write minimal implementation**

Implement:
- blob path metadata on `StoredObject`
- deterministic object id helper shared by memory and S3 stores
- store factory plus configuration parsing for memory vs S3
- MinIO-backed `Put` implementation with bucket auto-create

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/storage/blob/...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/storage/blob internal/platform/config/config.go
git commit -m "feat: add configurable blob storage backends"
```

### Task 2: Add Startup Migration Tests

**Files:**
- Create: `internal/platform/db/migrations_test.go`
- Create: `internal/platform/db/migrations.go`
- Modify: `cmd/platform-api/main.go`

- [ ] **Step 1: Write the failing tests**

Add tests that expect the migration runner to load SQL files from `db/migrations` in sorted order and apply them through a simple executor interface.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/platform/db/...`
Expected: FAIL because no runtime migration runner exists.

- [ ] **Step 3: Write minimal implementation**

Implement:
- embedded migration file loading
- ordered application helper
- startup hook in `cmd/platform-api/main.go` that runs migrations after connecting to PostgreSQL and before serving HTTP

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/platform/db/...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add cmd/platform-api/main.go internal/platform/db
git commit -m "feat: apply database migrations at startup"
```

### Task 3: Add Deployment Packaging Assets

**Files:**
- Create: `Dockerfile`
- Create: `deploy/offline-arm64/docker-compose.yml`
- Create: `deploy/offline-arm64/.env.example`
- Create: `deploy/offline-arm64/start.sh`
- Create: `deploy/offline-arm64/stop.sh`
- Create: `deploy/offline-arm64/load-images.sh`
- Create: `scripts/package-offline-arm64.sh`
- Modify: `README.md`
- Modify: `README_ch.md`
- Modify: `docs/runbooks/local-dev.md`
- Modify: `docs/runbooks/local-dev_ch.md`

- [ ] **Step 1: Write the failing test or verification target**

Define the expected artifact layout:
- platform image tar
- postgres image tar
- minio image tar
- compose assets and env template
- single final tar.gz archive

- [ ] **Step 2: Run verification to show the artifact cannot yet be produced**

Run: `bash scripts/package-offline-arm64.sh`
Expected: FAIL because Dockerfile and packaging assets do not exist yet.

- [ ] **Step 3: Write minimal implementation**

Implement:
- multi-stage Dockerfile for the API
- offline compose stack with API, PostgreSQL, and MinIO
- packaging script that builds `linux/arm64`, pulls dependency images for `arm64`, saves them into tar files, and creates a final archive
- operator scripts for load/start/stop
- docs for server-side usage

- [ ] **Step 4: Run packaging and verify it succeeds**

Run: `bash scripts/package-offline-arm64.sh`
Expected: PASS and produce `dist/project-filesystem-platform-linux-arm64-offline.tar.gz`

- [ ] **Step 5: Commit**

```bash
git add Dockerfile deploy scripts README.md README_ch.md docs/runbooks
git commit -m "feat: add offline arm64 deployment bundle"
```

### Task 4: Verify End-to-End Deployment Archive

**Files:**
- Modify as needed based on verification results

- [ ] **Step 1: Load the packaged images locally**

Run the generated `load-images.sh` or equivalent against the packaged image tars.

- [ ] **Step 2: Start the stack from the extracted deployment directory**

Run `./start.sh`
Expected: PostgreSQL, MinIO, and API containers become healthy or running.

- [ ] **Step 3: Verify health and a minimal API flow**

Run:
- `curl http://127.0.0.1:9424/healthz`
- create a project
- initialize workspace
- upload a content object

Expected: all calls succeed with the packaged stack.

- [ ] **Step 4: Final regression check**

Run: `docker run --rm -v "$PWD":/src -w /src golang:1.26 sh -lc "go test ./..."`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "docs: verify offline arm64 deployment flow"
```
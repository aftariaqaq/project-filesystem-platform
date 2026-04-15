# Project Filesystem Platform

A Go-based collaborative project filesystem platform with explicit workspace commits, path policy enforcement, file locks, project-side skill collection, outbox-driven logs, and admin controls.

## Current Scope

This repository currently includes:

- project creation and workspace-template initialization
- effective policy version tracking
- materialized workspace path metadata
- content-object upload with MinIO-backed blob storage and explicit commit flow
- file reads, list-children/tree traversal, version history, batch latest lookup, and file locks
- project-side skill submission with deduplication
- outbox-driven log and index materialization
- admin force-release and exception ACL endpoints
- integration, unit, and end-to-end tests

## Quick Start

1. Start dependencies:

```bash
make compose-up
```

2. Set environment variables:

```bash
PLATFORM_API_ADDR=127.0.0.1:9424
PLATFORM_DATABASE_URL=postgres://platform:platform@127.0.0.1:9425/platform?sslmode=disable
PLATFORM_CONTROL_TOKEN=replace-with-a-strong-control-token
PLATFORM_DATA_TOKEN=replace-with-a-strong-data-token
PLATFORM_COLLECTION_TOKEN=replace-with-a-strong-collection-token
PLATFORM_ADMIN_TOKEN=replace-with-a-strong-admin-token
PLATFORM_BLOB_DRIVER=s3
PLATFORM_BLOB_S3_ENDPOINT=127.0.0.1:9426
PLATFORM_BLOB_S3_REGION=us-east-1
PLATFORM_BLOB_S3_BUCKET=platform-content
PLATFORM_BLOB_S3_ACCESS_KEY=replace-with-a-minio-access-key
PLATFORM_BLOB_S3_SECRET_KEY=replace-with-a-minio-secret-key
PLATFORM_BLOB_S3_USE_SSL=false
```

3. Run the API:

```bash
make run-api
```

4. Run tests:

```bash
make test
make test-integration
make test-e2e
```

5. Start the standalone frontend portal:

```bash
cd frontend
npm install
npm run dev
```

The standalone portal runs separately from the Go API. By default the connect screen points to `http://127.0.0.1:9424`, and when built behind the provided Nginx proxy you can set the default to `/api`.

If your network cannot reach the default Go module proxy, use:

```bash
GOPROXY=https://goproxy.cn,direct
GOSUMDB=off
```

## Offline ARM64 Bundle

An offline deployment archive is generated at:

- `dist/project-filesystem-platform-linux-arm64-offline.tar.gz`

Archive contents:

- `docker-compose.yml`
- `.env.example`
- `start.sh`
- `stop.sh`
- `load-images.sh`
- offline image tar files for the API, PostgreSQL, and MinIO

Target server workflow:

1. upload `project-filesystem-platform-linux-arm64-offline.tar.gz`
2. extract it on the ARM64 server
3. optionally copy `.env.example` to `.env` and edit credentials or ports
4. run `./start.sh`

The packaged stack starts:

- `project-filesystem-platform-api:offline-arm64`
- `project-filesystem-platform-postgres:offline-arm64`
- `project-filesystem-platform-minio:offline-arm64`

## Repository Layout

- `cmd/platform-api`: main HTTP API binary
- `cmd/collector-sidecar`: project-side collector entrypoint
- `internal/control`: project, template, and policy services
- `internal/versioning`: commit and read services
- `internal/workspace`: path metadata and policy materialization
- `internal/collection`: project-side skill collection logic
- `internal/outbox`: event publishing and async worker
- `internal/admin`: admin control services
- `db/migrations`: PostgreSQL schema migrations
- `tests/integration`: integration coverage by vertical slice
- `tests/e2e`: happy-path end-to-end coverage
- `frontend`: standalone React + Vite portal
- `deploy/frontend`: sample Docker Compose deployment for the portal

## Documentation

- API overview: [docs/api/project-filesystem-api.md](docs/api/project-filesystem-api.md)
- API 中文版: [docs/api/project-filesystem-api_ch.md](docs/api/project-filesystem-api_ch.md)
- Local development runbook: [docs/runbooks/local-dev.md](docs/runbooks/local-dev.md)
- 本地开发中文版: [docs/runbooks/local-dev_ch.md](docs/runbooks/local-dev_ch.md)
- Server deployment runbook: [docs/runbooks/server-deployment.md](docs/runbooks/server-deployment.md)
- 服务器部署中文版: [docs/runbooks/server-deployment_ch.md](docs/runbooks/server-deployment_ch.md)
- GitHub publishing runbook: [docs/runbooks/github-publishing.md](docs/runbooks/github-publishing.md)
- GitHub 发布中文版: [docs/runbooks/github-publishing_ch.md](docs/runbooks/github-publishing_ch.md)
- Frontend portal design: [docs/superpowers/specs/2026-04-02-frontend-portal-design.md](docs/superpowers/specs/2026-04-02-frontend-portal-design.md)
- Agent filesystem guide: [docs/runbooks/agent-filesystem-usage.md](docs/runbooks/agent-filesystem-usage.md)
- Agent 文件系统调用指南: [docs/runbooks/agent-filesystem-usage_ch.md](docs/runbooks/agent-filesystem-usage_ch.md)
- Workspace policy spec: [docs/superpowers/specs/2026-04-01-workspace-policy-design.md](docs/superpowers/specs/2026-04-01-workspace-policy-design.md)
- Workspace policy 中文版: [docs/superpowers/specs/2026-04-01-workspace-policy-design_ch.md](docs/superpowers/specs/2026-04-01-workspace-policy-design_ch.md)

## Main Workflows

### Control Plane

- create a project
- initialize `/workspace` from a template
- read the current effective policy version

### Data Plane

- upload content objects
- submit explicit commits with `base_snapshot_id`
- read files by path, list children, inspect recursive trees, and query history
- acquire, renew, and release file locks

## Frontend Deployment

The repository now includes a separately deployed frontend portal under `frontend/`.

For local frontend development:

```bash
cd frontend
npm install
npm test
npm run build
```

For a proxy-based container deployment:

```bash
docker compose -f deploy/frontend/docker-compose.yml up --build -d
```

This compose stack:

- builds the frontend with `VITE_DEFAULT_API_BASE_URL=/api`
- serves the SPA through Nginx on `127.0.0.1:9430`
- proxies `/api/*` to `http://127.0.0.1:9424/*`

### Collection Plane

- submit project-side skill manifests
- deduplicate by local skill identity and revision
- asynchronously materialize skill indexes and reports

### Management Plane

- force-release active locks
- create exception ACLs
- inspect async job state

## Status

The current implementation is intentionally minimal but fully wired and test-covered across the planned v1 slices. It is a strong working baseline for later hardening, storage integration upgrades, and richer policy and audit behavior.

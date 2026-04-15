# Local Development

## Prerequisites

- Go 1.26+
- Docker Desktop or another Docker engine

## Start Dependencies

```bash
make compose-up
```

This starts:

- PostgreSQL on `127.0.0.1:9425`
- MinIO on `127.0.0.1:9426`
- MinIO console on `127.0.0.1:9427`

## Recommended Environment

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

Optional:

- `PLATFORM_SKILLS_ROOT`: local directory scanned by the collector sidecar for `.skill-origin.json`
- if `PLATFORM_BLOB_DRIVER` is omitted, the API falls back to in-memory blob storage

## Run The API

```bash
make run-api
```

The API binary wires:

- control plane routes
- data plane routes
- collection plane routes
- management plane routes
- outbox processing hooks for commit and skill submission workflows

## Run The Standalone Frontend Portal

```bash
cd frontend
npm install
npm run dev
```

Defaults:

- Vite dev server: `http://127.0.0.1:5173`
- default portal API base URL: `http://127.0.0.1:9424`

If you want the browser to avoid direct cross-origin requests, build and serve the frontend behind the provided Nginx proxy:

```bash
docker compose -f deploy/frontend/docker-compose.yml up --build -d
```

That deployment serves the SPA on `127.0.0.1:9430` and forwards `/api/*` to `http://127.0.0.1:9424/*`.

## Run The Collector Sidecar

```bash
PLATFORM_SKILLS_ROOT=/path/to/local/skills make run-collector
```

The current sidecar implementation:

- scans for local skill directories that contain `.skill-origin.json`
- can package a skill directory as a zip archive through the collector helpers
- can upload a manifest to the collection plane through the uploader helper

## Test Commands

```bash
make test
make test-integration
make test-e2e
```

If your network cannot reach the default Go module proxy, set:

```bash
GOPROXY=https://goproxy.cn,direct
GOSUMDB=off
```

before running Go commands.

## Inspect Jobs And Logs

After a successful explicit commit:

- a `workspace_commit_logged` event is inserted into `outbox_events`
- the worker materializes a `log_runs` row and a `jobs` row

After an accepted skill submission:

- a `skill_submission_received` event is inserted into `outbox_events`
- the worker materializes `skill_indexes`, `collection_reports`, and a `jobs` row

Useful SQL checks:

```sql
select * from jobs order by created_at desc;
select * from log_runs order by created_at desc;
select * from skill_indexes order by updated_at desc;
select * from outbox_events order by created_at desc;
```

## Stop Dependencies

```bash
make compose-down
```

## Build Offline ARM64 Archive

For ARM64 server delivery, create the offline bundle:

```bash
./scripts/package-offline-arm64.sh
```

This produces:

```text
dist/project-filesystem-platform-linux-arm64-offline.tar.gz
```

The archive includes:

- the `linux/arm64` API image
- offline `linux/arm64` PostgreSQL and MinIO images
- `docker-compose.yml`
- `.env.example`
- `start.sh`, `stop.sh`, and `load-images.sh`

## Frontend Build Verification

Use these commands when validating the standalone portal:

```bash
cd frontend
npm test
npm run build
docker build -t project-filesystem-frontend ./frontend
```
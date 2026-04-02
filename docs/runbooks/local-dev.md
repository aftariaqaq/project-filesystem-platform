# Local Development

## Prerequisites

- Go 1.26+
- Docker Desktop or another Docker engine

## Start Dependencies

```bash
make compose-up
```

This starts:

- PostgreSQL on `127.0.0.1:5432`
- MinIO on `127.0.0.1:9000`
- MinIO console on `127.0.0.1:9001`

## Recommended Environment

```bash
PLATFORM_API_ADDR=127.0.0.1:8080
PLATFORM_DATABASE_URL=postgres://platform:platform@127.0.0.1:5432/platform?sslmode=disable
PLATFORM_CONTROL_TOKEN=control-token
PLATFORM_DATA_TOKEN=data-token
PLATFORM_COLLECTION_TOKEN=collection-token
PLATFORM_ADMIN_TOKEN=admin-token
```

Optional:

- `PLATFORM_SKILLS_ROOT`: local directory scanned by the collector sidecar for `.skill-origin.json`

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

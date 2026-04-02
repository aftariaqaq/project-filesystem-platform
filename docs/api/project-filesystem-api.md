# Project Filesystem API

## Overview

This service exposes four HTTP surfaces:

- control plane: project creation, workspace-template initialization, and current policy lookup
- data plane: content upload, explicit commits, file reads, and file locks
- collection plane: project-side skill submissions
- management plane: admin force-release and exception ACL creation

All endpoints exchange JSON. Authentication uses bearer tokens scoped by surface.

## Environment

Required environment variables for the API process:

- `PLATFORM_API_ADDR`: listen address, for example `127.0.0.1:8080`
- `PLATFORM_DATABASE_URL`: PostgreSQL DSN, for example `postgres://platform:platform@127.0.0.1:5432/platform?sslmode=disable`
- `PLATFORM_CONTROL_TOKEN`
- `PLATFORM_DATA_TOKEN`
- `PLATFORM_COLLECTION_TOKEN`
- `PLATFORM_ADMIN_TOKEN`

## Control Plane

### `POST /projects`

Create a project.

```json
{
  "project_id": "demo-project",
  "name": "demo-project"
}
```

### `POST /projects/{project_id}/workspace-template:init`

Initialize the `/workspace` structure from a template. Template node paths must stay under `/workspace`.

### `GET /projects/{project_id}/policy-version/current`

Return the current effective policy version pointer for the project.

## Data Plane

### `POST /projects/{project_id}/content-objects`

Upload a content object before commit.

```json
{
  "content": "{\"site\":\"A\"}",
  "content_type": "application/json"
}
```

### `POST /projects/{project_id}/commits`

Create an explicit workspace commit. The request must include `base_snapshot_id`.

```json
{
  "base_snapshot_id": "snap-123",
  "message": "update site json",
  "author_user": "surveyor.zhang",
  "author_agent": "surveyor.zhang.agent",
  "operations": [
    {
      "op": "update_file",
      "path": "/workspace/工勘/结构化数据/site-A.json",
      "content_ref": "obj-123"
    }
  ]
}
```

Conflict responses return HTTP `409` with the current snapshot id. Paths under `lock_policy=required` also return `409` with `error.code = "lock_required"` unless a valid lock token is supplied.

### `GET /projects/{project_id}/files/by-path?path=...`

Read the current file version metadata for one path.

### `GET /projects/{project_id}/files/history?path=...`

Read version history for the logical file currently mapped to the path.

### `POST /projects/{project_id}/files/batch-get-latest`

Fetch the latest metadata for multiple paths in one request.

### Locks

- `POST /projects/{project_id}/locks`
- `POST /projects/{project_id}/locks/{lock_id}/renew`
- `POST /projects/{project_id}/locks/{lock_id}/release`

## Collection Plane

### `POST /projects/{project_id}/skills/submissions`

Submit a project-side skill package manifest. Duplicate detection uses:

- primary: `project_id + local_skill_id + local_revision_hint`
- fallback: `project_id + source_user + source_local_path + local_revision_hint`

Accepted submissions emit an outbox event so indexes and reports can be materialized asynchronously.

## Management Plane

### `POST /admin/projects/{project_id}/locks/{lock_id}/force-release`

Force-release an active file lock.

### `POST /admin/projects/{project_id}/exception-acls`

Create a user-level exception ACL.

```json
{
  "path": "/workspace/工勘",
  "subject_type": "user",
  "subject": "expert.wang",
  "permissions": ["write"],
  "effect": "allow",
  "reason": "项目阶段性校核需要"
}
```

## Jobs And Derived Records

Accepted skill submissions and successful commits create outbox events. The worker materializes:

- `log_runs` and `log_indexes` for workspace commit activity
- `skill_indexes` and `collection_reports` for accepted skill submissions
- `jobs` rows tracking asynchronous work state

`GET /jobs/{job_id}` returns the current job status.

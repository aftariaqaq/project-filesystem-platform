# Project Filesystem API

## Overview

This service exposes one anonymous health endpoint plus four authenticated HTTP surfaces:

- health: process liveness
- control plane: project creation, workspace-template initialization, current policy lookup
- data plane: content upload, explicit commits, file reads, file locks
- collection plane: project-side skill submissions
- management plane: admin lock overrides, exception ACL creation, job lookup

All endpoints exchange JSON.

## Authentication

Use a bearer token scoped by surface:

| Surface | Header | Token source |
| --- | --- | --- |
| health | none | anonymous |
| control | `Authorization: Bearer <token>` | `PLATFORM_CONTROL_TOKEN` |
| data | `Authorization: Bearer <token>` | `PLATFORM_DATA_TOKEN` |
| collection | `Authorization: Bearer <token>` | `PLATFORM_COLLECTION_TOKEN` |
| admin | `Authorization: Bearer <token>` | `PLATFORM_ADMIN_TOKEN` |

Unauthorized requests currently return:

```json
{
  "status": "error",
  "error": {
    "code": "unauthorized",
    "message": "missing or invalid token"
  }
}
```

Most handler-level validation failures use this error envelope:

```json
{
  "status": "error",
  "error": {
    "code": "invalid_request",
    "message": "..."
  }
}
```

## Environment

Required environment variables for the API process:

- `PLATFORM_API_ADDR`: listen address, for example `127.0.0.1:9424`
- `PLATFORM_DATABASE_URL`: PostgreSQL DSN, for example `postgres://platform:platform@127.0.0.1:9425/platform?sslmode=disable`
- `PLATFORM_CONTROL_TOKEN`
- `PLATFORM_DATA_TOKEN`
- `PLATFORM_COLLECTION_TOKEN`
- `PLATFORM_ADMIN_TOKEN`

## Health

### `GET /healthz`

Auth surface: anonymous

Response:

```json
{
  "status": "ok"
}
```

## Control Plane

### `POST /projects`

Auth surface: control

Create a project and its mutable head pointer.

Request:

```json
{
  "project_id": "demo-project",
  "name": "demo-project"
}
```

Response `201 Created`:

```json
{
  "project_id": "demo-project",
  "name": "demo-project"
}
```

Notes:

- `project_id` and `name` are required.
- Duplicate project ids currently surface as a generic server error from PostgreSQL rather than a custom application code.

### `POST /projects/{project_id}/workspace-template:init`

Auth surface: control

Initialize `/workspace` from a template, create the first workspace snapshot, and materialize effective policies into `path_nodes`.

Request:

```json
{
  "version": 1,
  "workspace_template": {
    "name": "telecom-room-project",
    "description": "Telecom room project workspace",
    "defaults": {
      "content_type": "mixed",
      "sync_mode": "auto",
      "version_policy": "snapshot",
      "lock_policy": "none"
    },
    "nodes": [
      {
        "id": "survey",
        "name": "Survey",
        "path": "/workspace/survey",
        "type": "directory",
        "purpose": "Shared survey material",
        "owner_roles": ["surveyor"],
        "acl": [
          {
            "subject_type": "role",
            "subject": "surveyor",
            "permissions": ["read", "write"]
          }
        ],
        "policies": {
          "content_type": "mixed",
          "sync_mode": "auto",
          "version_policy": "snapshot",
          "lock_policy": "none"
        },
        "children": [
          {
            "id": "survey-structured",
            "name": "Structured Data",
            "path": "/workspace/survey/structured-data",
            "type": "directory",
            "purpose": "Structured survey output",
            "owner_roles": [],
            "acl": [],
            "policies": {
              "content_type": "structured_text",
              "sync_mode": "auto",
              "version_policy": "commit_dag",
              "lock_policy": "required"
            },
            "children": []
          }
        ]
      }
    ]
  }
}
```

Response `201 Created`:

```json
{
  "template_id": "tpl-123",
  "snapshot_id": "snap-123",
  "policy_version_id": "pv-123"
}
```

Validation rules enforced by the current implementation:

- every node must have `id` and `name`
- every node `type` must be `directory`
- every node path must stay under `/workspace/`
- child node paths must be nested under the parent path
- node ids and paths must be unique within the template
- `content_type` must be one of `structured_text`, `binary_mixed`, `mixed`
- `sync_mode` must be one of `auto`, `manual`, `scheduled`
- `version_policy` must be one of `commit_dag`, `object_versioned`, `snapshot`, `hybrid`
- `lock_policy` must be one of `none`, `advisory`, `required`

### `GET /projects/{project_id}/policy-version/current`

Auth surface: control

Return the effective policy version pointer for the project head.

Response `200 OK`:

```json
{
  "project_id": "demo-project",
  "policy_version_id": "pv-123",
  "status": "effective"
}
```

## Data Plane

### `POST /projects/{project_id}/content-objects`

Auth surface: data

Upload a content object before creating a commit.

Request:

```json
{
  "content": "{\"site\":\"A\"}",
  "content_type": "application/json"
}
```

Response `201 Created`:

```json
{
  "content_ref": "obj-7f0c2f3ad5b2a9f1",
  "checksum": "sha256:7f0c2f3ad5b2a9f1...",
  "size": 12,
  "content_type": "application/json"
}
```

Notes:

- `content` is submitted inline as a JSON string, not as multipart upload.
- The current local implementation deduplicates by derived `content_ref`.

### `POST /projects/{project_id}/commits`

Auth surface: data

Create an explicit workspace commit.

Request:

```json
{
  "base_snapshot_id": "snap-123",
  "message": "update site json",
  "author_user": "surveyor.zhang",
  "author_agent": "surveyor.zhang.agent",
  "operations": [
    {
      "op": "update_file",
      "path": "/workspace/survey/structured-data/site-A.json",
      "content_ref": "obj-123",
      "base_file_version_id": "",
      "lock_token": "tok-123"
    }
  ]
}
```

Response `201 Created`:

```json
{
  "result_snapshot_id": "snap-456",
  "change_set_id": "chg-456"
}
```

Current implementation notes:

- `base_snapshot_id` is required.
- at least one operation is required.
- the only supported `operations[].op` value is `update_file`.
- `lock_token` is required when the effective path policy is `lock_policy=required`.
- `base_file_version_id` is accepted by the request schema but is not currently enforced by the commit service.

Stale snapshot conflict response `409 Conflict`:

```json
{
  "status": "conflict",
  "project_id": "demo-project",
  "base_snapshot_id": "snap-123",
  "current_snapshot_id": "snap-999",
  "message": "conflict detected; commit rejected"
}
```

Required-lock conflict response `409 Conflict`:

```json
{
  "status": "error",
  "error": {
    "code": "lock_required",
    "message": "lock required for path /workspace/survey/structured-data/site-A.json"
  }
}
```

### `GET /projects/{project_id}/files/by-path`

Auth surface: data

Query parameters:

- `path` required
- `snapshot_id` optional; if omitted, the current project head snapshot is used

Response `200 OK`:

```json
{
  "path": "/workspace/survey/structured-data/site-A.json",
  "logical_file_id": "lf-123",
  "file_version_id": "fv-123",
  "content_ref": "obj-123",
  "snapshot_id": "snap-456"
}
```

### `GET /projects/{project_id}/files/children`

Auth surface: data

Return only the direct children of one directory path.

Query parameters:

- `path` required
- `snapshot_id` optional; if omitted, the current project head snapshot is used

Response `200 OK`:

```json
[
  {
    "path": "/workspace/survey",
    "entry_type": "directory",
    "snapshot_id": "snap-456"
  }
]
```

Notes:

- this endpoint is non-recursive
- `/workspace` is supported as a synthetic root even though the current materialized snapshot stores project directories under it rather than a dedicated `/workspace` row

### `GET /projects/{project_id}/files/tree`

Auth surface: data

Return the recursive subtree rooted at one path.

Query parameters:

- `path` required
- `snapshot_id` optional; if omitted, the current project head snapshot is used

Response `200 OK`:

```json
{
  "path": "/workspace",
  "entry_type": "directory",
  "snapshot_id": "snap-456",
  "children": [
    {
      "path": "/workspace/survey",
      "entry_type": "directory",
      "snapshot_id": "snap-456",
      "children": [
        {
          "path": "/workspace/survey/structured-data",
          "entry_type": "directory",
          "snapshot_id": "snap-456",
          "children": [
            {
              "path": "/workspace/survey/structured-data/site-A.json",
              "entry_type": "file",
              "logical_file_id": "lf-123",
              "file_version_id": "fv-123",
              "content_ref": "obj-123",
              "snapshot_id": "snap-456"
            }
          ]
        }
      ]
    }
  ]
}
```

### `GET /projects/{project_id}/files/history`

Auth surface: data

Query parameters:

- `path` required

Response `200 OK`:

```json
[
  {
    "path": "/workspace/survey/structured-data/site-A.json",
    "logical_file_id": "lf-123",
    "file_version_id": "fv-002",
    "content_ref": "obj-b",
    "snapshot_id": ""
  },
  {
    "path": "/workspace/survey/structured-data/site-A.json",
    "logical_file_id": "lf-123",
    "file_version_id": "fv-001",
    "content_ref": "obj-a",
    "snapshot_id": ""
  }
]
```

Notes:

- history is ordered by descending file version index
- the current implementation returns an empty `snapshot_id` in history rows because the history query is keyed by logical file version lineage rather than a specific snapshot row

### `POST /projects/{project_id}/files/batch-get-latest`

Auth surface: data

Request:

```json
{
  "paths": [
    "/workspace/survey/structured-data/site-A.json",
    "/workspace/survey/structured-data/site-B.json"
  ]
}
```

Response `200 OK`:

```json
[
  {
    "path": "/workspace/survey/structured-data/site-A.json",
    "logical_file_id": "lf-123",
    "file_version_id": "fv-123",
    "content_ref": "obj-123",
    "snapshot_id": "snap-456"
  },
  {
    "path": "/workspace/survey/structured-data/site-B.json",
    "logical_file_id": "lf-124",
    "file_version_id": "fv-124",
    "content_ref": "obj-124",
    "snapshot_id": "snap-456"
  }
]
```

### `POST /projects/{project_id}/locks`

Auth surface: data

Acquire an advisory or required lock token for a path.

Request:

```json
{
  "path": "/workspace/survey/structured-data/site-A.json",
  "owner_user": "designer.li",
  "owner_agent": "designer.li.agent"
}
```

Response `201 Created`:

```json
{
  "lock_id": "lk-123",
  "path": "/workspace/survey/structured-data/site-A.json",
  "token": "tok-123",
  "expires_at": "2026-04-02T11:00:00Z"
}
```

Notes:

- `project_id` and `path` are required by the service layer.
- locks currently expire 60 minutes after acquisition.

### `POST /projects/{project_id}/locks/{lock_id}/renew`

Auth surface: data

Request:

```json
{
  "token": "tok-123"
}
```

Response `200 OK`:

```json
{
  "renewed": true
}
```

### `POST /projects/{project_id}/locks/{lock_id}/release`

Auth surface: data

Request:

```json
{
  "token": "tok-123"
}
```

Response `200 OK`:

```json
{
  "released": true
}
```

## Collection Plane

### `POST /projects/{project_id}/skills/submissions`

Auth surface: collection

Submit a project-side skill package manifest.

Request:

```json
{
  "manifest_version": 1,
  "local_skill_id": "ls-1",
  "skill_name": "rack-layout-helper",
  "origin_type": "local_new",
  "base_skill_id": "",
  "base_release_version": "",
  "local_revision_hint": "tree-sha256:a",
  "package_name": "ls-1.zip",
  "package_checksum": "sha256:abcd",
  "package_size": 1024,
  "source_user": "zhangsan",
  "source_agent": "designer.zhang.agent",
  "source_host": "host-01",
  "source_local_path": "C:/Users/zhangsan/.codex/skills/rack-layout-helper",
  "classification": "new_skill_candidate"
}
```

Response `201 Created`:

```json
{
  "submission_id": "subm-123",
  "accepted": true
}
```

Duplicate submissions currently return `201 Created` with the existing submission id and `accepted: false`:

```json
{
  "submission_id": "subm-123",
  "accepted": false
}
```

Duplicate detection keys:

- primary: `project_id + local_skill_id + local_revision_hint`
- fallback: `project_id + source_user + source_local_path + local_revision_hint`

Minimum enforced validation:

- route `project_id` is required
- `local_skill_id` is required
- `local_revision_hint` is required

Accepted submissions emit an outbox event so indexes and reports can be materialized asynchronously.

## Management Plane

### `POST /admin/projects/{project_id}/locks/{lock_id}/force-release`

Auth surface: admin

Force-release an active file lock without a caller-supplied lock token.

Response `200 OK`:

```json
{
  "released": true
}
```

### `POST /admin/projects/{project_id}/exception-acls`

Auth surface: admin

Create a user-level exception ACL.

Request:

```json
{
  "path": "/workspace/survey",
  "subject_type": "user",
  "subject": "expert.wang",
  "permissions": ["write"],
  "effect": "allow",
  "reason": "temporary review access"
}
```

Response `201 Created`:

```json
{
  "exception_acl_id": "eacl-123"
}
```

Minimum enforced validation:

- `project_id`, `path`, and `subject` are required

### `GET /jobs/{job_id}`

Auth surface: admin

Return current asynchronous job state.

Response `200 OK`:

```json
{
  "job_id": "job-123",
  "status": "done",
  "job_type": "workspace_commit_logged"
}
```

If the job does not exist, the API returns `404 Not Found`:

```json
{
  "status": "error",
  "error": {
    "code": "job_not_found",
    "message": "..."
  }
}
```

## Derived Records

Accepted skill submissions and successful commits create outbox events. The worker materializes:

- `log_runs` and `log_indexes` for workspace commit activity
- `skill_indexes` and `collection_reports` for accepted skill submissions
- `jobs` rows tracking asynchronous work state

Current job types produced by the implementation include:

- `workspace_commit_logged`
- `skill_submission_received`
# Agent Filesystem Usage Guide

This guide explains how an agent should call the Project Filesystem Platform in day-to-day work. It is intentionally workflow-oriented: use the API reference for full schemas, and use this document for decision-making and sequencing.

## Intended Reader

Use this guide when you are building or configuring an agent that needs to:

- inspect a project workspace
- read files or directory structure
- write file content through explicit commits
- cooperate with other agents through file locks
- recover from snapshot conflicts or lock requirements

For exact request and response schemas, see [../api/project-filesystem-api.md](../api/project-filesystem-api.md).

## Default Local Endpoints

Local development defaults:

- API base URL: `http://127.0.0.1:9424`
- PostgreSQL: `127.0.0.1:9425`
- MinIO API: `127.0.0.1:9426`
- MinIO Console: `127.0.0.1:9427`

The API surfaces use different bearer tokens:

- control plane: `PLATFORM_CONTROL_TOKEN`
- data plane: `PLATFORM_DATA_TOKEN`
- collection plane: `PLATFORM_COLLECTION_TOKEN`
- admin plane: `PLATFORM_ADMIN_TOKEN`

Most agent filesystem actions use the data-plane token.

## Endpoint Selection

Choose the smallest API that answers the current question:

| Goal | Recommended endpoint |
| --- | --- |
| Check service liveness | `GET /healthz` |
| Create a project | `POST /projects` |
| Initialize `/workspace` from a template | `POST /projects/{project_id}/workspace-template:init` |
| Read one exact file path | `GET /projects/{project_id}/files/by-path` |
| List one directory level | `GET /projects/{project_id}/files/children` |
| Read a recursive subtree | `GET /projects/{project_id}/files/tree` |
| Read file version history | `GET /projects/{project_id}/files/history` |
| Read several known paths at once | `POST /projects/{project_id}/files/batch-get-latest` |
| Upload new content before commit | `POST /projects/{project_id}/content-objects` |
| Create a workspace commit | `POST /projects/{project_id}/commits` |
| Acquire or manage a lock | `POST /projects/{project_id}/locks` and related lock endpoints |

Practical guidance:

- Prefer `children` for navigation and file-picker style exploration.
- Prefer `tree` only when the agent truly needs a recursive snapshot of one subtree.
- Prefer `by-path` when the path is already known.
- Prefer `batch-get-latest` when you already know several exact file paths.

## Recommended Agent Workflow

### 1. Discover the current workspace shape

Start with a shallow query:

```bash
curl -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  "http://127.0.0.1:9424/projects/demo-project/files/children?path=/workspace"
```

Use `children` to step into the part of the workspace you need. Avoid calling `tree` on `/workspace` unless the workspace is known to be small.

### 2. Read the current target state

If the agent knows the exact file path, read it directly:

```bash
curl -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  "http://127.0.0.1:9424/projects/demo-project/files/by-path?path=/workspace/survey/structured-data/site-A.json"
```

Record the returned `snapshot_id`, `logical_file_id`, and `file_version_id`. The `snapshot_id` is especially important for the next commit.

### 3. Acquire a lock when coordination matters

If the path is shared, likely to be edited concurrently, or a previous commit returned `lock_required`, acquire a lock before uploading content and committing:

```bash
curl -X POST \
  -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "path": "/workspace/survey/structured-data/site-A.json",
    "owner_user": "agent.operator",
    "owner_agent": "agent.operator.worker"
  }' \
  "http://127.0.0.1:9424/projects/demo-project/locks"
```

Keep the returned `lock_id` and `token`.

### 4. Upload the new content object

```bash
curl -X POST \
  -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "content": "{\"site\":\"A\",\"status\":\"updated\"}",
    "content_type": "application/json"
  }' \
  "http://127.0.0.1:9424/projects/demo-project/content-objects"
```

Record the returned `content_ref`.

### 5. Submit an explicit commit

Use the latest known `snapshot_id` as `base_snapshot_id`. If you acquired a lock, include its token on the operation.

```bash
curl -X POST \
  -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "base_snapshot_id": "snap-123",
    "message": "update site-A survey output",
    "author_user": "agent.operator",
    "author_agent": "agent.operator.worker",
    "operations": [
      {
        "op": "update_file",
        "path": "/workspace/survey/structured-data/site-A.json",
        "content_ref": "obj-123",
        "base_file_version_id": "fv-123",
        "lock_token": "tok-123"
      }
    ]
  }' \
  "http://127.0.0.1:9424/projects/demo-project/commits"
```

Record the returned `result_snapshot_id`. That becomes the new head snapshot for follow-up operations.

### 6. Release the lock after the commit

```bash
curl -X POST \
  -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"token":"tok-123"}' \
  "http://127.0.0.1:9424/projects/demo-project/locks/lk-123/release"
```

Always release locks promptly when the agent is done with the file.

## Conflict and Retry Rules

Agents should treat write operations as optimistic and retryable.

### `409 Conflict` with stale snapshot

If commit creation returns a conflict such as:

```json
{
  "status": "conflict",
  "base_snapshot_id": "snap-123",
  "current_snapshot_id": "snap-999"
}
```

the agent should:

1. re-read the target file or directory state from the latest head
2. regenerate content if the upstream change matters
3. retry the commit with `base_snapshot_id = current_snapshot_id`

Do not blindly retry the same request body without first refreshing context.

### `409` with `lock_required`

If commit creation fails with `error.code = lock_required`, the agent should:

1. acquire a lock for the target path
2. retry the commit with `operations[].lock_token`

### Missing file or path

If `files/by-path` returns `404`, treat the path as absent in the selected snapshot. The agent should decide whether it needs to create or update the file and then commit accordingly.

## Reading Strategies

Use these patterns to keep agent behavior efficient:

- Use `children` for stepwise traversal of large directories.
- Use `tree` when the agent needs to reason about a whole subtree in one shot.
- Use `history` before overwriting a file if rollback or provenance matters.
- Use `batch-get-latest` when one task depends on several known files.
- Use `snapshot_id` on read endpoints when you need a stable historical view instead of the mutable project head.

Example historical read:

```bash
curl -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  "http://127.0.0.1:9424/projects/demo-project/files/by-path?path=/workspace/survey/structured-data/site-A.json&snapshot_id=snap-456"
```

## Lock Lifecycle Tips

Recommended lock discipline for agents:

- acquire the lock as late as possible
- renew the lock if a long-running edit is still in progress
- release the lock in success and failure paths
- avoid holding one lock while exploring unrelated directories

Renewal example:

```bash
curl -X POST \
  -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"token":"tok-123"}' \
  "http://127.0.0.1:9424/projects/demo-project/locks/lk-123/renew"
```

## Minimal End-to-End Sequence

For most file-writing agents, the happy path is:

1. `GET /files/by-path` or `GET /files/children`
2. optional `POST /locks`
3. `POST /content-objects`
4. `POST /commits`
5. optional `POST /locks/{lock_id}/release`

For read-only agents, the happy path is usually:

1. `GET /files/children`
2. `GET /files/tree` or `GET /files/by-path`
3. optional `GET /files/history`

## When To Read The API Reference

Use the API reference when you need:

- the exact JSON schema for a request body
- the exact response envelope for an endpoint
- precise authentication scope details
- collection-plane or admin-plane endpoint details

Reference: [../api/project-filesystem-api.md](../api/project-filesystem-api.md)
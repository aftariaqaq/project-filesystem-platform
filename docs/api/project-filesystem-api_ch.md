# 项目文件系统 API

## 概览

这个服务暴露 1 个匿名健康检查接口，以及 4 个需要鉴权的 HTTP 接口面：

- 健康面：进程存活检查
- 控制面：项目创建、工作区模板初始化、当前策略查询
- 数据面：内容上传、显式提交、文件读取、文件锁
- 采集面：项目侧技能提交
- 管理面：管理员解锁、例外 ACL 创建、异步任务查询

所有接口都使用 JSON。

## 鉴权

使用按接口面划分作用域的 Bearer Token：

| 接口面 | Header | Token 来源 |
| --- | --- | --- |
| health | 无 | 匿名访问 |
| control | `Authorization: Bearer <token>` | `PLATFORM_CONTROL_TOKEN` |
| data | `Authorization: Bearer <token>` | `PLATFORM_DATA_TOKEN` |
| collection | `Authorization: Bearer <token>` | `PLATFORM_COLLECTION_TOKEN` |
| admin | `Authorization: Bearer <token>` | `PLATFORM_ADMIN_TOKEN` |

未授权请求当前会返回：

```json
{
  "status": "error",
  "error": {
    "code": "unauthorized",
    "message": "missing or invalid token"
  }
}
```

大多数参数校验失败会使用下面这类错误包络：

```json
{
  "status": "error",
  "error": {
    "code": "invalid_request",
    "message": "..."
  }
}
```

## 环境变量

API 进程需要以下环境变量：

- `PLATFORM_API_ADDR`：监听地址，例如 `127.0.0.1:9424`
- `PLATFORM_DATABASE_URL`：PostgreSQL DSN，例如 `postgres://platform:platform@127.0.0.1:9425/platform?sslmode=disable`
- `PLATFORM_CONTROL_TOKEN`
- `PLATFORM_DATA_TOKEN`
- `PLATFORM_COLLECTION_TOKEN`
- `PLATFORM_ADMIN_TOKEN`

## 健康检查

### `GET /healthz`

鉴权面：匿名

响应：

```json
{
  "status": "ok"
}
```

## 控制面

### `POST /projects`

鉴权面：control

创建项目以及对应的可变 head 指针。

请求：

```json
{
  "project_id": "demo-project",
  "name": "demo-project"
}
```

响应 `201 Created`：

```json
{
  "project_id": "demo-project",
  "name": "demo-project"
}
```

说明：

- `project_id` 和 `name` 必填。
- 如果项目 id 重复，当前实现会直接透传 PostgreSQL 的通用错误，而不是自定义业务错误码。

### `POST /projects/{project_id}/workspace-template:init`

鉴权面：control

根据模板初始化 `/workspace`，创建第一版工作区快照，并把生效策略物化到 `path_nodes`。

请求：

```json
{
  "version": 1,
  "workspace_template": {
    "name": "telecom-room-project",
    "description": "机房工程项目工作区",
    "defaults": {
      "content_type": "mixed",
      "sync_mode": "auto",
      "version_policy": "snapshot",
      "lock_policy": "none"
    },
    "nodes": [
      {
        "id": "survey",
        "name": "工勘",
        "path": "/workspace/工勘",
        "type": "directory",
        "purpose": "共享工勘资料",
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
            "name": "结构化数据",
            "path": "/workspace/工勘/结构化数据",
            "type": "directory",
            "purpose": "结构化工勘输出",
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

响应 `201 Created`：

```json
{
  "template_id": "tpl-123",
  "snapshot_id": "snap-123",
  "policy_version_id": "pv-123"
}
```

当前实现会校验：

- 每个节点都必须有 `id` 和 `name`
- 每个节点的 `type` 只能是 `directory`
- 每个节点路径都必须位于 `/workspace/` 之下
- 子节点路径必须嵌套在父路径之下
- 模板内节点 `id` 和 `path` 必须唯一
- `content_type` 只能取 `structured_text`、`binary_mixed`、`mixed`
- `sync_mode` 只能取 `auto`、`manual`、`scheduled`
- `version_policy` 只能取 `commit_dag`、`object_versioned`、`snapshot`、`hybrid`
- `lock_policy` 只能取 `none`、`advisory`、`required`

### `GET /projects/{project_id}/policy-version/current`

鉴权面：control

返回项目 head 当前生效的策略版本指针。

响应 `200 OK`：

```json
{
  "project_id": "demo-project",
  "policy_version_id": "pv-123",
  "status": "effective"
}
```

## 数据面

### `POST /projects/{project_id}/content-objects`

鉴权面：data

在创建 commit 之前先上传内容对象。

请求：

```json
{
  "content": "{\"site\":\"A\"}",
  "content_type": "application/json"
}
```

响应 `201 Created`：

```json
{
  "content_ref": "obj-7f0c2f3ad5b2a9f1",
  "checksum": "sha256:7f0c2f3ad5b2a9f1...",
  "size": 12,
  "content_type": "application/json"
}
```

说明：

- `content` 是内联 JSON 字符串，不是 multipart 上传。
- 当前本地实现会按派生出的 `content_ref` 去重。

### `POST /projects/{project_id}/commits`

鉴权面：data

创建一次显式工作区提交。

请求：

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
      "content_ref": "obj-123",
      "base_file_version_id": "",
      "lock_token": "tok-123"
    }
  ]
}
```

响应 `201 Created`：

```json
{
  "result_snapshot_id": "snap-456",
  "change_set_id": "chg-456"
}
```

当前实现说明：

- `base_snapshot_id` 必填。
- `operations` 至少要有一项。
- 目前唯一支持的 `operations[].op` 是 `update_file`。
- 当目标路径的生效策略是 `lock_policy=required` 时，必须传 `lock_token`。
- `base_file_version_id` 已经出现在请求结构里，但当前 commit 服务还没有真正校验它。

快照过期冲突响应 `409 Conflict`：

```json
{
  "status": "conflict",
  "project_id": "demo-project",
  "base_snapshot_id": "snap-123",
  "current_snapshot_id": "snap-999",
  "message": "conflict detected; commit rejected"
}
```

必需锁冲突响应 `409 Conflict`：

```json
{
  "status": "error",
  "error": {
    "code": "lock_required",
    "message": "lock required for path /workspace/工勘/结构化数据/site-A.json"
  }
}
```

### `GET /projects/{project_id}/files/by-path`

鉴权面：data

查询参数：

- `path` 必填
- `snapshot_id` 可选；不传时默认使用项目当前 head 快照

响应 `200 OK`：

```json
{
  "path": "/workspace/工勘/结构化数据/site-A.json",
  "logical_file_id": "lf-123",
  "file_version_id": "fv-123",
  "content_ref": "obj-123",
  "snapshot_id": "snap-456"
}
```

### `GET /projects/{project_id}/files/children`

鉴权面：data

返回某个目录路径下一层的直接子节点。

查询参数：

- `path` 必填
- `snapshot_id` 可选；不传时默认使用项目当前 head 快照

响应 `200 OK`：

```json
[
  {
    "path": "/workspace/工勘",
    "entry_type": "directory",
    "snapshot_id": "snap-456"
  }
]
```

说明：

- 这个接口不递归
- 即使当前物化快照里没有专门的 `/workspace` 行，`/workspace` 仍然可以作为合成根目录使用

### `GET /projects/{project_id}/files/tree`

鉴权面：data

返回某个路径为根的递归子树。

查询参数：

- `path` 必填
- `snapshot_id` 可选；不传时默认使用项目当前 head 快照

响应 `200 OK`：

```json
{
  "path": "/workspace",
  "entry_type": "directory",
  "snapshot_id": "snap-456",
  "children": [
    {
      "path": "/workspace/工勘",
      "entry_type": "directory",
      "snapshot_id": "snap-456",
      "children": [
        {
          "path": "/workspace/工勘/结构化数据",
          "entry_type": "directory",
          "snapshot_id": "snap-456",
          "children": [
            {
              "path": "/workspace/工勘/结构化数据/site-A.json",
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

鉴权面：data

查询参数：

- `path` 必填

响应 `200 OK`：

```json
[
  {
    "path": "/workspace/工勘/结构化数据/site-A.json",
    "logical_file_id": "lf-123",
    "file_version_id": "fv-002",
    "content_ref": "obj-b",
    "snapshot_id": ""
  },
  {
    "path": "/workspace/工勘/结构化数据/site-A.json",
    "logical_file_id": "lf-123",
    "file_version_id": "fv-001",
    "content_ref": "obj-a",
    "snapshot_id": ""
  }
]
```

说明：

- 历史按文件版本号倒序返回。
- 当前实现里的历史查询是按逻辑文件版本链查的，所以返回项中的 `snapshot_id` 目前会是空字符串。

### `POST /projects/{project_id}/files/batch-get-latest`

鉴权面：data

请求：

```json
{
  "paths": [
    "/workspace/工勘/结构化数据/site-A.json",
    "/workspace/工勘/结构化数据/site-B.json"
  ]
}
```

响应 `200 OK`：

```json
[
  {
    "path": "/workspace/工勘/结构化数据/site-A.json",
    "logical_file_id": "lf-123",
    "file_version_id": "fv-123",
    "content_ref": "obj-123",
    "snapshot_id": "snap-456"
  },
  {
    "path": "/workspace/工勘/结构化数据/site-B.json",
    "logical_file_id": "lf-124",
    "file_version_id": "fv-124",
    "content_ref": "obj-124",
    "snapshot_id": "snap-456"
  }
]
```

### `POST /projects/{project_id}/locks`

鉴权面：data

为某个路径申请 advisory 或 required 类型的锁 token。

请求：

```json
{
  "path": "/workspace/工勘/结构化数据/site-A.json",
  "owner_user": "designer.li",
  "owner_agent": "designer.li.agent"
}
```

响应 `201 Created`：

```json
{
  "lock_id": "lk-123",
  "path": "/workspace/工勘/结构化数据/site-A.json",
  "token": "tok-123",
  "expires_at": "2026-04-02T11:00:00Z"
}
```

说明：

- service 层要求 `project_id` 和 `path` 必填。
- 当前锁的过期时间是申请后 60 分钟。

### `POST /projects/{project_id}/locks/{lock_id}/renew`

鉴权面：data

请求：

```json
{
  "token": "tok-123"
}
```

响应 `200 OK`：

```json
{
  "renewed": true
}
```

### `POST /projects/{project_id}/locks/{lock_id}/release`

鉴权面：data

请求：

```json
{
  "token": "tok-123"
}
```

响应 `200 OK`：

```json
{
  "released": true
}
```

## 采集面

### `POST /projects/{project_id}/skills/submissions`

鉴权面：collection

提交项目侧技能包清单。

请求：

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

响应 `201 Created`：

```json
{
  "submission_id": "subm-123",
  "accepted": true
}
```

如果命中去重，当前仍返回 `201 Created`，但会带上已存在的 `submission_id`，并且 `accepted: false`：

```json
{
  "submission_id": "subm-123",
  "accepted": false
}
```

去重键：

- 主键：`project_id + local_skill_id + local_revision_hint`
- 回退键：`project_id + source_user + source_local_path + local_revision_hint`

当前最小校验：

- 路由里的 `project_id` 必填
- `local_skill_id` 必填
- `local_revision_hint` 必填

被接受的提交会发出 outbox 事件，以便异步物化索引和报表。

## 管理面

### `POST /admin/projects/{project_id}/locks/{lock_id}/force-release`

鉴权面：admin

无需调用方提供锁 token，直接强制释放一个活动锁。

响应 `200 OK`：

```json
{
  "released": true
}
```

### `POST /admin/projects/{project_id}/exception-acls`

鉴权面：admin

创建一条用户级例外 ACL。

请求：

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

响应 `201 Created`：

```json
{
  "exception_acl_id": "eacl-123"
}
```

当前最小校验：

- `project_id`、`path`、`subject` 必填

### `GET /jobs/{job_id}`

鉴权面：admin

返回当前异步任务状态。

响应 `200 OK`：

```json
{
  "job_id": "job-123",
  "status": "done",
  "job_type": "workspace_commit_logged"
}
```

如果任务不存在，会返回 `404 Not Found`：

```json
{
  "status": "error",
  "error": {
    "code": "job_not_found",
    "message": "..."
  }
}
```

## 派生记录

被接受的技能提交和成功的显式提交都会创建 outbox 事件。worker 会物化：

- `log_runs` 与 `log_indexes`，用于记录工作区提交活动
- `skill_indexes` 与 `collection_reports`，用于记录被接受的技能提交
- `jobs` 记录，用于跟踪异步工作状态

当前实现会产生的任务类型包括：

- `workspace_commit_logged`
- `skill_submission_received`
# Workspace File Structure And Policy Declarations

## Scope

This document captures the currently agreed declaration models for:

- `/workspace` file structure
- permission and strategy declarations for project policy management

It only covers the project file system layer. It does not cover agent workflow, approval workflow, email flow, or business-side conflict resolution.

## Fixed Project Roots

Each project has the following fixed root directories:

```text
/
  system/
  workspace/
  skills/
  logs/
```

Rules:

- Only `/workspace` may be customized by a project-specific template.
- `/system`, `/skills`, and `/logs` are platform-managed roots.
- Project templates and policy declarations must not create or modify root-level directories outside `/workspace`.

## Workspace File Structure Declaration

`/workspace` is declared by a simple template produced during project initialization.

Current scope constraint:

- Workspace structure is created once during project initialization.
- Runtime structural adjustments do not use declarative workspace mutation.
- Existing projects adjust structure through ordinary file system operations such as creating paths, deleting paths, and moving files.

### Top-Level Shape

```yaml
version: 1

workspace_template:
  name: telecom-room-project
  description: 机房工程项目工作区模板

  defaults:
    sync_mode: auto
    version_policy: snapshot
    lock_policy: none
    content_type: mixed
    inheritance:
      acl: true
      policies: true

  nodes:
    - id: survey
      name: 工勘
      path: /workspace/工勘
      type: directory
      purpose: 存放工勘阶段共享资料
      owner_roles: [surveyor]
      acl:
        - subject_type: role
          subject: surveyor
          permissions: [list, read, write]
        - subject_type: role
          subject: designer
          permissions: [list, read]
      policies:
        content_type: mixed
        sync_mode: auto
        version_policy: snapshot
        lock_policy: advisory
      children:
        - id: survey_raw
          name: 原始资料
          path: /workspace/工勘/原始资料
          type: directory
          purpose: 上传原始 Excel、图片、PDF 等
          policies:
            content_type: binary_mixed
            sync_mode: auto
            version_policy: object_versioned
            lock_policy: none
        - id: survey_structured
          name: 结构化数据
          path: /workspace/工勘/结构化数据
          type: directory
          purpose: 存放结构化后的工勘数据
          policies:
            content_type: structured_text
            sync_mode: auto
            version_policy: commit_dag
            lock_policy: none
```

### `workspace_template` Fields

- `version`: declaration schema version.
- `workspace_template.name`: template name.
- `workspace_template.description`: human-readable description.
- `workspace_template.defaults`: default policies applied to nodes unless overridden.
- `workspace_template.nodes`: root node list under `/workspace`.

### Node Shape

Each workspace node represents a directory.

```yaml
id: design_topology
name: 拓扑
path: /workspace/设计/拓扑
type: directory
purpose: 存放连线拓扑与设计模型
owner_roles: [designer]
acl:
  - subject_type: role
    subject: designer
    permissions: [list, read, write, lock]
policies:
  content_type: mixed
  sync_mode: auto
  version_policy: hybrid
  lock_policy: required
children: []
```

Node fields:

- `id`: stable node identifier.
- `name`: display name.
- `path`: absolute project path. Must start with `/workspace/`.
- `type`: currently only `directory`.
- `purpose`: directory purpose description for users and agents.
- `owner_roles`: primary responsible roles for the directory.
- `acl`: access control entries attached to this node.
- `policies`: sync/version/content/lock strategies for this node.
- `children`: child directory nodes.

### ACL Entry Shape

```yaml
subject_type: role
subject: designer
permissions: [list, read, write, lock]
```

ACL fields:

- `subject_type`: currently `role`.
- `subject`: role name.
- `permissions`: allowed actions.

Supported permissions:

- `list`
- `read`
- `write`
- `delete`
- `lock`
- `manage_acl`

### Node Policy Shape

```yaml
content_type: structured_text
sync_mode: auto
version_policy: commit_dag
lock_policy: advisory
```

Supported values:

- `content_type`
  - `structured_text`
  - `binary_mixed`
  - `mixed`
- `sync_mode`
  - `auto`
  - `manual`
  - `scheduled`
- `version_policy`
  - `commit_dag`
  - `object_versioned`
  - `snapshot`
  - `hybrid`
- `lock_policy`
  - `none`
  - `advisory`
  - `required`

### Current Locking Constraint

Directory recursive locks are not supported in the current design.

- `lock_policy` only controls whether writes under that directory require or recommend file-level locks.
- Lock acquisition and validation are currently defined around file-level locks only.

### Validation Rules

- Every `path` must start with `/workspace/`.
- `id` values must be unique within the template.
- `path` values must be unique within the template.
- Parent and child paths must be properly nested.
- Only enumerated values are allowed for `permissions`, `content_type`, `sync_mode`, `version_policy`, and `lock_policy`.
- Template declarations must not reference `/system`, `/skills`, or `/logs`.

### Runtime Structure Changes

The workspace template only defines the initial project structure.

- After initialization, directory and file layout changes are handled by ordinary file system operations.
- Typical runtime operations include creating a new path, deleting an existing path, and moving files between paths.
- Runtime structure changes are not modeled as declarative template patches in the current design.
- Newly created paths inherit the effective ACL and policy defaults of their parent path unless explicitly overridden later by policy changes.

## Permission Policy Declaration

Policy configuration is separated from runtime state.

- PM agents may submit policy drafts.
- Administrators review and approve them.
- The platform only executes approved policy versions.
- In the current scope, policy changes only target existing paths. They do not mutate workspace structure.

### Policy Objects

The current design uses four main objects:

- `policy_version`
- `policy_patch`
- `policy_change_request`
- `policy_review_record`

### `policy_version`

`policy_version` is the effective, complete policy snapshot for a project.

```json
{
  "policy_version_id": "pv-0007",
  "project_id": "p-001",
  "base_policy_version_id": "pv-0006",
  "workspace_template_version": 3,
  "status": "effective",
  "effective_from": "2026-04-01T09:30:00Z",
  "created_by": "admin.wang",
  "approved_change_request_id": "pcr-102",
  "snapshot": {
    "nodes": [],
    "acl": [],
    "policies": []
  }
}
```

Fields:

- `policy_version_id`: unique policy version ID.
- `project_id`: target project.
- `base_policy_version_id`: previous effective version.
- `workspace_template_version`: related template version number.
- `status`: current state, such as `effective`.
- `effective_from`: activation time.
- `created_by`: user who caused the version to be created.
- `approved_change_request_id`: source approval record.
- `snapshot`: complete effective policy snapshot.

### `policy_patch`

`policy_patch` describes an incremental ACL or policy change proposed against the current project policy.

```json
{
  "patch_id": "pp-778",
  "project_id": "p-001",
  "base_policy_version_id": "pv-0006",
  "scope": "/workspace",
  "operations": [
    {
      "op": "update_node_meta",
      "path": "/workspace/设计/拓扑",
      "meta": {
        "purpose": "存放连线拓扑、设计模型和校核输入材料"
      }
    },
    {
      "op": "replace_acl",
      "path": "/workspace/设计/拓扑",
      "acl": [
        {
          "subject_type": "role",
          "subject": "designer",
          "permissions": ["list", "read", "write", "lock"]
        },
        {
          "subject_type": "role",
          "subject": "expert",
          "permissions": ["list", "read"]
        }
      ]
    },
    {
      "op": "update_policies",
      "path": "/workspace/设计/拓扑",
      "policies": {
        "lock_policy": "required"
      }
    }
  ]
}
```

Supported patch operations for the current design:

- `update_node_meta`
- `replace_acl`
- `update_policies`

Notes:

- `scope` is currently limited to `/workspace`.
- Patch operations only apply to paths that already exist in the effective workspace structure.
- Structure-changing operations are not part of policy patches in v1.
- Path creation, deletion, and file moves are executed through ordinary file system operations and governed by the effective permissions and inherited policies on the affected paths.

### `policy_change_request`

`policy_change_request` is the reviewable change request submitted by a PM agent.

```json
{
  "change_request_id": "pcr-102",
  "project_id": "p-001",
  "type": "workspace_policy_change",
  "status": "pending_review",
  "proposed_by_user": "pm.li",
  "proposed_by_agent": "pm.li.agent",
  "base_policy_version_id": "pv-0006",
  "patch_id": "pp-778",
  "title": "强化拓扑目录锁策略并更新用途说明",
  "reason": "当前项目进入专家校核阶段，需要收紧关键目录策略并补充目录用途描述",
  "validation_result": {
    "schema_valid": true,
    "path_valid": true,
    "security_risk_level": "medium",
    "warnings": [
      "lock_policy changed from advisory to required"
    ]
  },
  "created_at": "2026-04-01T09:00:00Z"
}
```

Fields:

- `change_request_id`: review request ID.
- `project_id`: target project.
- `type`: currently `workspace_policy_change`.
- `status`: review status.
- `proposed_by_user`: PM user identity.
- `proposed_by_agent`: PM agent identity.
- `base_policy_version_id`: version the patch is based on.
- `patch_id`: referenced patch.
- `title`: short summary.
- `reason`: change rationale.
- `validation_result`: pre-review validation summary.
- `created_at`: request time.

### `policy_review_record`

`policy_review_record` captures the administrator review decision.

```json
{
  "review_id": "pr-221",
  "change_request_id": "pcr-102",
  "reviewer_user": "admin.wang",
  "decision": "approved",
  "comment": "目录结构合理，锁策略调整符合当前阶段要求",
  "reviewed_at": "2026-04-01T09:20:00Z"
}
```

Fields:

- `review_id`: review record ID.
- `change_request_id`: reviewed request.
- `reviewer_user`: administrator identity.
- `decision`: for example `approved` or `rejected`.
- `comment`: review note.
- `reviewed_at`: decision time.

## Policy Governance Rules

- PM agents may propose policy changes but cannot directly activate them.
- Administrators review and approve policy changes before they become effective.
- Policy changes must be versioned and auditable.
- Runtime policy execution always reads from the effective `policy_version`.
- If the effective policy version has changed since a patch was created, the patch must be rebased or recreated against the latest version.
- Structural changes to `/workspace` are outside the policy patch mechanism.

## Out Of Scope For The Current Design

- directory recursive locks
- business-side conflict resolution
- workflow and approval process logic outside policy review
- runtime agent orchestration
- cross-project permissions
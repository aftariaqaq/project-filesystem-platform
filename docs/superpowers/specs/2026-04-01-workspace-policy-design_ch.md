# 工作区文件结构与策略声明

## 范围

本文档记录当前已经达成一致的声明模型，用于描述：

- `/workspace` 文件结构
- 面向项目策略管理的权限与策略声明

本文档仅覆盖项目文件系统层，不涉及 agent 工作流、审批流、邮件流或业务侧冲突处理。

## 固定项目根目录

每个项目都包含以下固定根目录：

```text
/
  system/
  workspace/
  skills/
  logs/
```

规则如下：

- 只有 `/workspace` 允许由项目模板定制。
- `/system`、`/skills` 和 `/logs` 都是平台托管根目录。
- 项目模板和策略声明不得在 `/workspace` 之外创建或修改根级目录。

## 工作区文件结构声明

`/workspace` 通过项目初始化阶段生成的简单模板进行声明。

当前范围约束：

- 工作区结构只在项目初始化时创建一次。
- 运行期结构调整不使用声明式工作区变更。
- 现有项目通过普通文件系统操作调整结构，例如创建路径、删除路径和移动文件。

### 顶层形态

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

### `workspace_template` 字段

- `version`：声明 schema 版本。
- `workspace_template.name`：模板名称。
- `workspace_template.description`：便于理解的描述。
- `workspace_template.defaults`：节点未显式覆盖时生效的默认策略。
- `workspace_template.nodes`：`/workspace` 下的根节点列表。

### 节点结构

每个 workspace 节点表示一个目录。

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

节点字段说明：

- `id`：稳定节点标识。
- `name`：展示名称。
- `path`：项目内绝对路径，必须以 `/workspace/` 开头。
- `type`：当前仅支持 `directory`。
- `purpose`：面向用户和 agent 的目录用途说明。
- `owner_roles`：目录的主要责任角色。
- `acl`：挂载在该节点上的访问控制项。
- `policies`：该节点的同步、版本、内容、锁策略。
- `children`：子目录节点列表。

### ACL 条目结构

```yaml
subject_type: role
subject: designer
permissions: [list, read, write, lock]
```

ACL 字段说明：

- `subject_type`：当前固定为 `role`。
- `subject`：角色名。
- `permissions`：允许的动作。

支持的权限：

- `list`
- `read`
- `write`
- `delete`
- `lock`
- `manage_acl`

### 节点策略结构

```yaml
content_type: structured_text
sync_mode: auto
version_policy: commit_dag
lock_policy: advisory
```

支持的取值：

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

### 当前锁约束

当前设计不支持目录递归锁。

- `lock_policy` 只控制该目录下写入是否需要或建议文件级锁。
- 锁获取与校验当前都以文件级锁为单位定义。

### 校验规则

- 每个 `path` 都必须以 `/workspace/` 开头。
- 模板内 `id` 必须唯一。
- 模板内 `path` 必须唯一。
- 父子路径必须是正确的嵌套关系。
- `permissions`、`content_type`、`sync_mode`、`version_policy`、`lock_policy` 只能使用枚举值。
- 模板声明不得引用 `/system`、`/skills` 或 `/logs`。

### 运行期结构变化

workspace 模板只定义项目的初始结构。

- 初始化完成后，目录和文件布局变化通过普通文件系统操作完成。
- 典型运行期操作包括创建新路径、删除现有路径、在不同路径之间移动文件。
- 当前设计不把运行期结构变化建模为声明式模板补丁。
- 新创建的路径会继承父路径的有效 ACL 与策略默认值，除非后续策略变更显式覆盖。

## 权限策略声明

策略配置与运行态分离。

- PM agent 可以提交策略草案。
- 管理员负责审核与批准。
- 平台只执行已经批准的策略版本。
- 在当前范围内，策略变更只允许作用于已有路径，不允许改变工作区结构。

### 策略对象

当前设计使用四类主要对象：

- `policy_version`
- `policy_patch`
- `policy_change_request`
- `policy_review_record`

### `policy_version`

`policy_version` 表示某个项目当前生效的、完整的策略快照。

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

字段说明：

- `policy_version_id`：唯一策略版本 ID。
- `project_id`：目标项目。
- `base_policy_version_id`：前一个生效版本。
- `workspace_template_version`：关联的模板版本号。
- `status`：当前状态，例如 `effective`。
- `effective_from`：生效时间。
- `created_by`：触发该版本生成的用户。
- `approved_change_request_id`：来源审批记录。
- `snapshot`：完整的有效策略快照。

### `policy_patch`

`policy_patch` 描述针对当前项目策略的增量 ACL 或策略变更。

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

当前设计支持的 patch 操作：

- `update_node_meta`
- `replace_acl`
- `update_policies`

说明：

- `scope` 当前只允许 `/workspace`。
- Patch 操作只作用于当前有效工作区结构中已经存在的路径。
- v1 中，策略 patch 不包含结构变更操作。
- 路径创建、删除和文件移动由普通文件系统操作执行，并受目标路径上的有效权限和继承策略约束。

### `policy_change_request`

`policy_change_request` 是 PM agent 提交、供审核的变更请求。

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

字段说明：

- `change_request_id`：审核请求 ID。
- `project_id`：目标项目。
- `type`：当前固定为 `workspace_policy_change`。
- `status`：审核状态。
- `proposed_by_user`：提出变更的 PM 用户身份。
- `proposed_by_agent`：提出变更的 PM agent 身份。
- `base_policy_version_id`：该 patch 所基于的版本。
- `patch_id`：引用的 patch。
- `title`：简短摘要。
- `reason`：变更原因。
- `validation_result`：审核前校验结果摘要。
- `created_at`：请求创建时间。

### `policy_review_record`

`policy_review_record` 记录管理员的审核决定。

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

字段说明：

- `review_id`：审核记录 ID。
- `change_request_id`：被审核的请求 ID。
- `reviewer_user`：管理员身份。
- `decision`：例如 `approved` 或 `rejected`。
- `comment`：审核备注。
- `reviewed_at`：审核时间。

## 策略治理规则

- PM agent 可以提出策略变更，但不能直接激活。
- 管理员必须先审核并批准，策略变更才能生效。
- 策略变更必须具备版本化和可审计能力。
- 运行期策略执行始终从当前生效的 `policy_version` 读取。
- 如果 patch 创建之后生效策略版本已经变化，则该 patch 必须基于最新版本重新 rebase 或重建。
- `/workspace` 的结构变化不属于策略 patch 机制范围。

## 当前设计的非目标范围

- 目录递归锁
- 业务侧冲突处理
- 策略审核之外的工作流与审批流程逻辑
- 运行时 agent 编排
- 跨项目权限
# Agent 文件系统调用指南

这份文档用于指导 agent 在日常任务里如何调用 Project Filesystem Platform。它不是接口字段清单，而是偏“工作流”和“决策顺序”的使用说明；如果需要精确请求体和响应体，请配合 API 文档一起看。

## 适用场景

当你在开发或配置一个 agent，并且它需要做下面这些事情时，请优先阅读这份指南：

- 浏览项目工作区结构
- 读取文件或目录树
- 通过显式 commit 写入文件内容
- 通过文件锁与其他 agent 协作
- 处理快照冲突或必需加锁的提交失败

完整接口定义见：[../api/project-filesystem-api_ch.md](../api/project-filesystem-api_ch.md)

## 本地默认地址

本地开发默认端口如下：

- API 基地址：`http://127.0.0.1:9424`
- PostgreSQL：`127.0.0.1:9425`
- MinIO API：`127.0.0.1:9426`
- MinIO Console：`127.0.0.1:9427`

API 分为不同鉴权面：

- 控制面：`PLATFORM_CONTROL_TOKEN`
- 数据面：`PLATFORM_DATA_TOKEN`
- 采集面：`PLATFORM_COLLECTION_TOKEN`
- 管理面：`PLATFORM_ADMIN_TOKEN`

绝大多数“文件系统调用”都属于数据面。

## 接口选择建议

优先选“能回答当前问题的最小接口”：

| 目标 | 推荐接口 |
| --- | --- |
| 检查服务存活 | `GET /healthz` |
| 创建项目 | `POST /projects` |
| 根据模板初始化 `/workspace` | `POST /projects/{project_id}/workspace-template:init` |
| 读取一个确定路径的文件 | `GET /projects/{project_id}/files/by-path` |
| 只列出某目录下一层子节点 | `GET /projects/{project_id}/files/children` |
| 递归读取某个子树 | `GET /projects/{project_id}/files/tree` |
| 读取文件版本历史 | `GET /projects/{project_id}/files/history` |
| 批量读取多个已知路径 | `POST /projects/{project_id}/files/batch-get-latest` |
| 上传待提交内容对象 | `POST /projects/{project_id}/content-objects` |
| 创建工作区显式提交 | `POST /projects/{project_id}/commits` |
| 获取或管理文件锁 | `POST /projects/{project_id}/locks` 及相关锁接口 |

实际调用时可以按下面的原则判断：

- 做目录导航时优先用 `children`
- 只有确实需要完整子树上下文时再用 `tree`
- 已知精确文件路径时优先用 `by-path`
- 已知多个精确文件路径时优先用 `batch-get-latest`

## 推荐调用流程

### 1. 先了解当前工作区结构

从浅层查询开始：

```bash
curl -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  "http://127.0.0.1:9424/projects/demo-project/files/children?path=/workspace"
```

用 `children` 一层层进入目标目录。除非你明确知道工作区很小，否则不要一上来就对 `/workspace` 调 `tree`。

### 2. 读取目标文件当前状态

如果 agent 已经知道目标文件路径，可以直接读取：

```bash
curl -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  "http://127.0.0.1:9424/projects/demo-project/files/by-path?path=/workspace/survey/structured-data/site-A.json"
```

把返回里的 `snapshot_id`、`logical_file_id`、`file_version_id` 记下来，其中 `snapshot_id` 对下一次提交尤其重要。

### 3. 需要协作时先加锁

如果目标路径可能被并发修改、属于多人共享区域，或者你之前提交时收到了 `lock_required`，就先获取锁，再上传内容和提交：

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

把返回的 `lock_id` 和 `token` 保存起来。

### 4. 上传新的内容对象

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

记录返回的 `content_ref`。

### 5. 发起显式 commit

把最新已知的 `snapshot_id` 放到 `base_snapshot_id`。如果已经拿到锁，就把锁 token 带到操作项里。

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

把响应里的 `result_snapshot_id` 记下来，后续读取或下一次提交都应该基于它继续。

### 6. 提交完成后及时释放锁

```bash
curl -X POST \
  -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"token":"tok-123"}' \
  "http://127.0.0.1:9424/projects/demo-project/locks/lk-123/release"
```

agent 处理完目标文件后，应尽快释放锁。

## 冲突与重试规则

写操作应按“乐观并发、可重试”来设计。

### 遇到 stale snapshot 的 `409 Conflict`

如果创建 commit 时收到类似：

```json
{
  "status": "conflict",
  "base_snapshot_id": "snap-123",
  "current_snapshot_id": "snap-999"
}
```

agent 应该这样处理：

1. 重新读取目标文件或目标目录的最新状态
2. 如果上游变更会影响当前输出，就重新生成内容
3. 用 `current_snapshot_id` 作为新的 `base_snapshot_id` 再次提交

不要在不刷新上下文的前提下机械重放原请求。

### 遇到 `lock_required`

如果 commit 失败并返回 `error.code = lock_required`，agent 应该：

1. 先为目标路径获取锁
2. 将 `operations[].lock_token` 带上后重试 commit

### 文件不存在

如果 `files/by-path` 返回 `404`，说明这个路径在当前快照下不存在。此时 agent 需要自行判断：这是一次新建，还是调用路径错了，然后再决定后续提交动作。

## 读取策略建议

为了让 agent 行为更高效，建议遵循这些模式：

- 用 `children` 做逐层遍历，适合大目录
- 用 `tree` 一次性拿完整子树，适合需要整体推理的场景
- 覆盖写入前如果关心回滚或溯源，先看 `history`
- 一个任务依赖多个已知文件时，用 `batch-get-latest`
- 需要稳定历史视图时，在读取接口上带 `snapshot_id`，不要依赖可变的当前 head

历史快照读取示例：

```bash
curl -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  "http://127.0.0.1:9424/projects/demo-project/files/by-path?path=/workspace/survey/structured-data/site-A.json&snapshot_id=snap-456"
```

## 锁的生命周期建议

推荐 agent 按下面的原则使用锁：

- 尽量晚拿锁
- 长时间编辑时按需续租
- 成功和失败路径里都要释放锁
- 不要拿着一个文件锁去探索无关目录

续租示例：

```bash
curl -X POST \
  -H "Authorization: Bearer $PLATFORM_DATA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"token":"tok-123"}' \
  "http://127.0.0.1:9424/projects/demo-project/locks/lk-123/renew"
```

## 最小 happy path

对大多数“写文件 agent”来说，典型顺序是：

1. `GET /files/by-path` 或 `GET /files/children`
2. 可选：`POST /locks`
3. `POST /content-objects`
4. `POST /commits`
5. 可选：`POST /locks/{lock_id}/release`

对只读 agent 来说，典型顺序通常是：

1. `GET /files/children`
2. `GET /files/tree` 或 `GET /files/by-path`
3. 可选：`GET /files/history`

## 什么时候回到 API 文档

当你需要下面这些信息时，请回到 API 文档：

- 精确的请求体字段定义
- 精确的响应结构
- 详细鉴权范围
- 采集面或管理面的接口细节

参考文档：[../api/project-filesystem-api_ch.md](../api/project-filesystem-api_ch.md)
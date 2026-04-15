# 项目文件系统平台

这是一个基于 Go 的协作式项目文件系统平台，支持显式工作区提交、路径策略约束、文件锁、项目侧技能采集、基于 outbox 的日志物化，以及管理员控制能力。

## 当前范围

当前仓库已经实现：

- 项目创建与工作区模板初始化
- 当前生效策略版本跟踪
- 工作区路径元数据物化
- 基于 MinIO 的内容对象上传与显式提交流程
- 文件读取、children/tree 遍历、版本历史、批量最新读取与文件锁
- 项目侧技能提交与去重
- 基于 outbox 的日志与索引异步物化
- 管理员强制解锁与例外 ACL 接口
- 集成测试、单元测试与端到端测试

## 快速开始

1. 启动依赖：

```bash
make compose-up
```

2. 设置环境变量：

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

3. 启动 API：

```bash
make run-api
```

4. 运行测试：

```bash
make test
make test-integration
make test-e2e
```

5. 启动独立前端门户：

```bash
cd frontend
npm install
npm run dev
```

前端门户作为独立项目运行。默认连接页会预置 `http://127.0.0.1:9424`，如果使用仓库内提供的 Nginx 代理部署，可以在构建时把默认地址切到 `/api`。

如果网络无法访问默认 Go 模块代理，可以设置：

```bash
GOPROXY=https://goproxy.cn,direct
GOSUMDB=off
```

## 离线 ARM64 部署包

当前可以生成离线部署压缩包：

- `dist/project-filesystem-platform-linux-arm64-offline.tar.gz`

压缩包内包含：

- `docker-compose.yml`
- `.env.example`
- `start.sh`
- `stop.sh`
- `load-images.sh`
- API、PostgreSQL、MinIO 的离线镜像 tar 文件

目标服务器使用方式：

1. 上传 `project-filesystem-platform-linux-arm64-offline.tar.gz`
2. 在 ARM64 服务器上解压
3. 如有需要，将 `.env.example` 复制为 `.env` 并调整凭据或端口
4. 执行 `./start.sh`

打包后的服务栈会启动：

- `project-filesystem-platform-api:offline-arm64`
- `project-filesystem-platform-postgres:offline-arm64`
- `project-filesystem-platform-minio:offline-arm64`

## 仓库结构

- `cmd/platform-api`：主 HTTP API 二进制入口
- `cmd/collector-sidecar`：项目侧 collector 入口
- `internal/control`：项目、模板、策略服务
- `internal/versioning`：提交与读取服务
- `internal/workspace`：路径元数据与策略物化
- `internal/collection`：项目侧技能采集逻辑
- `internal/outbox`：事件发布与异步 worker
- `internal/admin`：管理员控制服务
- `db/migrations`：PostgreSQL schema 迁移
- `tests/integration`：按纵切片组织的集成测试
- `tests/e2e`：happy path 端到端测试
- `frontend`：独立的 React + Vite 门户前端
- `deploy/frontend`：前端门户的 Docker Compose 示例

## 文档入口

- API 概览：[docs/api/project-filesystem-api.md](docs/api/project-filesystem-api.md)
- API 中文版：[docs/api/project-filesystem-api_ch.md](docs/api/project-filesystem-api_ch.md)
- 本地开发 runbook：[docs/runbooks/local-dev.md](docs/runbooks/local-dev.md)
- 本地开发中文版：[docs/runbooks/local-dev_ch.md](docs/runbooks/local-dev_ch.md)
- 服务器部署文档：[docs/runbooks/server-deployment.md](docs/runbooks/server-deployment.md)
- 服务器部署中文版：[docs/runbooks/server-deployment_ch.md](docs/runbooks/server-deployment_ch.md)
- GitHub 发布文档：[docs/runbooks/github-publishing.md](docs/runbooks/github-publishing.md)
- GitHub 发布中文版：[docs/runbooks/github-publishing_ch.md](docs/runbooks/github-publishing_ch.md)
- 前端门户设计说明：[docs/superpowers/specs/2026-04-02-frontend-portal-design.md](docs/superpowers/specs/2026-04-02-frontend-portal-design.md)
- Agent 文件系统指南：[docs/runbooks/agent-filesystem-usage.md](docs/runbooks/agent-filesystem-usage.md)
- Agent 文件系统调用指南中文版：[docs/runbooks/agent-filesystem-usage_ch.md](docs/runbooks/agent-filesystem-usage_ch.md)
- 工作区策略说明：[docs/superpowers/specs/2026-04-01-workspace-policy-design.md](docs/superpowers/specs/2026-04-01-workspace-policy-design.md)
- 工作区策略中文版：[docs/superpowers/specs/2026-04-01-workspace-policy-design_ch.md](docs/superpowers/specs/2026-04-01-workspace-policy-design_ch.md)

## 主要流程

### 控制面

- 创建项目
- 根据模板初始化 `/workspace`
- 查询当前生效策略版本

### 数据面

- 上传内容对象
- 带 `base_snapshot_id` 发起显式提交
- 按路径读取文件、列出子节点、读取子树与历史版本
- 获取、续租、释放文件锁

## 前端部署

仓库现在已经包含独立部署的门户前端，目录位于 `frontend/`。

本地开发前端时可以执行：

```bash
cd frontend
npm install
npm test
npm run build
```

如果要走带代理的容器部署：

```bash
docker compose -f deploy/frontend/docker-compose.yml up --build -d
```

这套 compose 会：

- 用 `VITE_DEFAULT_API_BASE_URL=/api` 构建前端
- 通过 Nginx 在 `127.0.0.1:9430` 提供 SPA
- 将 `/api/*` 反向代理到 `http://127.0.0.1:9424/*`

### 采集面

- 提交项目侧技能 manifest
- 按本地技能身份与 revision 去重
- 异步物化技能索引与报表

### 管理面

- 强制释放活动锁
- 创建例外 ACL
- 查看异步任务状态

## 当前状态

当前实现有意保持为最小但完整可运行的版本，已经把 v1 计划中的核心纵切片串通并补齐测试覆盖，适合作为后续继续加固、升级存储集成和增强策略/审计能力的基础版本。
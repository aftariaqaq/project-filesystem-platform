# 本地开发

## 前置条件

- Go 1.26+
- Docker Desktop 或其他 Docker 引擎

## 启动依赖

```bash
make compose-up
```

这会启动：

- PostgreSQL，地址 `127.0.0.1:9425`
- MinIO，地址 `127.0.0.1:9426`
- MinIO 控制台，地址 `127.0.0.1:9427`

## 推荐环境变量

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

可选变量：

- `PLATFORM_SKILLS_ROOT`：collector sidecar 用来扫描 `.skill-origin.json` 的本地目录
- 如果不设置 `PLATFORM_BLOB_DRIVER`，API 会回退到内存对象存储

## 运行 API

```bash
make run-api
```

API 二进制会接入：

- 控制面路由
- 数据面路由
- 采集面路由
- 管理面路由
- 面向提交和技能提交流程的 outbox 处理钩子

## 运行独立前端门户

```bash
cd frontend
npm install
npm run dev
```

默认值：

- Vite 开发服务器：`http://127.0.0.1:5173`
- 门户默认 API 地址：`http://127.0.0.1:9424`

如果你希望浏览器不直接跨域访问远端 API，可以使用仓库里附带的 Nginx 代理部署：

```bash
docker compose -f deploy/frontend/docker-compose.yml up --build -d
```

这套部署会在 `127.0.0.1:9430` 提供 SPA，并把 `/api/*` 转发到 `http://127.0.0.1:9424/*`。

## 运行 Collector Sidecar

```bash
PLATFORM_SKILLS_ROOT=/path/to/local/skills make run-collector
```

当前 sidecar 实现支持：

- 扫描包含 `.skill-origin.json` 的本地技能目录
- 通过 collector helpers 将技能目录打包为 zip
- 通过 uploader helper 向采集面上传 manifest

## 测试命令

```bash
make test
make test-integration
make test-e2e
```

如果你的网络无法访问默认的 Go 模块代理，请先设置：

```bash
GOPROXY=https://goproxy.cn,direct
GOSUMDB=off
```

然后再执行 Go 命令。

## 查看 Jobs 与 Logs

当一次显式提交成功后：

- 会向 `outbox_events` 写入一条 `workspace_commit_logged` 事件
- worker 会物化一条 `log_runs` 记录和一条 `jobs` 记录

当一次技能提交被接受后：

- 会向 `outbox_events` 写入一条 `skill_submission_received` 事件
- worker 会物化 `skill_indexes`、`collection_reports` 和一条 `jobs` 记录

常用 SQL 检查：

```sql
select * from jobs order by created_at desc;
select * from log_runs order by created_at desc;
select * from skill_indexes order by updated_at desc;
select * from outbox_events order by created_at desc;
```

## 停止依赖

```bash
make compose-down
```

## 构建离线 ARM64 压缩包

面向 ARM64 服务器交付时，可以执行：

```bash
./scripts/package-offline-arm64.sh
```

生成：

```text
dist/project-filesystem-platform-linux-arm64-offline.tar.gz
```

压缩包包含：

- `linux/arm64` 的 API 镜像
- 离线 `linux/arm64` PostgreSQL 和 MinIO 镜像
- `docker-compose.yml`
- `.env.example`
- `start.sh`、`stop.sh`、`load-images.sh`

## 前端构建验证

验证独立门户时可以执行：

```bash
cd frontend
npm test
npm run build
docker build -t project-filesystem-frontend ./frontend
```
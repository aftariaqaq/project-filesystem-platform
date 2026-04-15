# 服务器部署指南

## 目的

这份文档说明如何把离线 ARM64 部署包放到 Linux 服务器上启动，以及在 SSH 连接断开后如何保持服务持续运行。

默认暴露端口如下：

- API：`9424`
- PostgreSQL：`9425`
- MinIO API：`9426`
- MinIO Console：`9427`

## 部署包

使用仓库生成的离线压缩包：

```text
dist/project-filesystem-platform-linux-arm64-offline.tar.gz
```

压缩包内容包括：

- `docker-compose.yml`
- `.env.example`
- `start.sh`
- `stop.sh`
- `load-images.sh`
- API、PostgreSQL、MinIO 的离线 Docker 镜像 tar 包

## 服务器要求

- Linux ARM64 服务器
- 已安装 Docker Engine，并支持 Docker Compose
- 有足够磁盘空间存放解压内容、Docker 镜像和数据目录

建议先检查：

```bash
uname -m
docker --version
docker compose version
```

架构应看到：

```text
aarch64
```

## 上传与解压

先把压缩包上传到服务器，然后执行：

```bash
mkdir -p /opt/project-filesystem-platform
cd /opt/project-filesystem-platform
tar -xzf project-filesystem-platform-linux-arm64-offline.tar.gz
cd project-filesystem-platform-linux-arm64-offline
```

如果实际解压目录名不同，请进入实际目录。

## 配置环境变量

先复制示例配置：

```bash
cp .env.example .env
```

如果需要，可以编辑 `.env` 调整：

- 服务密码
- API token
- 对外暴露端口
- MinIO bucket 或 region

当前默认值是：

```dotenv
POSTGRES_PORT=9425
MINIO_API_PORT=9426
MINIO_CONSOLE_PORT=9427
PLATFORM_HTTP_PORT=9424
```

## 启动服务

执行：

```bash
./start.sh
```

这个脚本会完成：

- 创建本地数据目录 `./data`
- 把离线镜像导入 Docker
- 执行 `docker compose up -d` 启动整套服务

所有服务都配置了 `restart: unless-stopped`，所以在 Docker 服务重启或服务器重启后，也会自动拉起，除非你显式停止它们。

## 为什么 SSH 断开后服务还会继续运行

启动命令本质上是：

```bash
docker compose up -d
```

这里的 `-d` 表示后台模式。容器创建完成后，它们由 Docker daemon 托管，而不是依赖当前 SSH 终端进程，因此：

- 启动完成后可以直接关闭终端
- SSH 断开不会导致容器退出
- 之后重新登录服务器，也不需要重复启动，除非你之前手动停过服务

正常情况下，服务运行本身不需要 `nohup`、`screen` 或 `tmux`。

这些工具只在你希望保留一个持续在线的 shell 会话用于看日志或排查问题时才有意义。

## 验证部署

查看容器状态：

```bash
docker compose ps
```

检查 API 健康检查：

```bash
curl http://127.0.0.1:9424/healthz
```

预期返回：

```json
{"status":"ok"}
```

查看最近日志：

```bash
docker compose logs --tail=100
```

实时跟日志：

```bash
docker compose logs -f platform-api
docker compose logs -f postgres
docker compose logs -f minio
```

浏览器访问 MinIO 控制台：

```text
http://<服务器IP>:9427
```

## 常用操作

停止整套服务：

```bash
./stop.sh
```

后续重新启动：

```bash
./start.sh
```

只重启 API：

```bash
docker compose restart platform-api
```

查看当前运行状态：

```bash
docker compose ps
```

## 数据持久化

持久化数据目录位于：

- `./data/postgres`
- `./data/minio`

除非你明确要清空数据库和对象存储，否则不要删除这两个目录。

## 升级流程

建议按包升级：

1. 备份 `./data`、`.env` 和必要运维记录。
2. 执行 `./stop.sh` 停止当前服务。
3. 上传新的离线压缩包。
4. 解压到新目录，或者谨慎替换旧目录。
5. 把旧的 `.env` 复制到新目录，并检查是否有新增配置项。
6. 执行 `./start.sh` 启动新版本。
7. 用 `docker compose ps` 和 `curl http://127.0.0.1:9424/healthz` 做验证。

## 可选：让日志观察会话在 SSH 断开后继续保留

服务本身不需要这样做，但如果你想保留一个持续的 shell 会话来实时看日志，可以使用 `tmux`：

```bash
tmux new -s platform
docker compose logs -f platform-api
```

按下面的快捷键暂时离开会话：

```bash
Ctrl+b d
```

之后重新连接：

```bash
tmux attach -t platform
```

## 故障排查

如果 `docker compose ps` 看到某个服务退出了：

```bash
docker compose logs --tail=200 <service-name>
```

如果端口被占用：

- 编辑 `.env`
- 修改冲突的对外端口
- 重新执行 `./start.sh`

如果 Docker 没有设置开机启动，可以执行：

```bash
sudo systemctl enable docker
sudo systemctl start docker
```

如果 API 健康正常，但外部仍无法访问：

- 确认服务器防火墙已放通 `9424`
- 确认安全组或上游网络策略已放通 `9424`
- 确认请求使用的是正确的服务器 IP
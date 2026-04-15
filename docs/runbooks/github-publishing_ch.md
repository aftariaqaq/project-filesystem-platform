# GitHub 发布指南

## 目的

这份文档说明如何把仓库发布到 GitHub，同时避免把部署密钥、本地压缩包和构建产物提交进去。

## 不应提交到仓库的内容

以下内容应保持在仓库之外：

- `.env` 和其他机器本地环境文件
- `dist/` 下的离线交付包
- `docs.zip` 这类临时压缩文件
- 前端构建产物
- 本地凭据、API token、访问密钥，以及私有服务器 IP 备注

仓库已经通过 `.gitignore` 忽略了主要的生成产物路径。

## 公共文档中的安全默认值

公开文档建议使用：

- `replace-with-a-strong-control-token` 这类占位 token
- `replace-with-a-minio-password` 这类占位 MinIO 凭据
- `http://127.0.0.1:9424` 这类通用本地地址

不要把真实生产值写进以下文件：

- `README.md`
- `README_ch.md`
- `docs/runbooks/*.md`
- `.env.example`

## 推荐发布流程

1. 检查当前工作树。
2. 确认已跟踪文件中没有真实凭据。
3. 提交完成脱敏后的源码和文档。
4. 创建或连接 GitHub 仓库。
5. 推送分支。
6. 大体积离线包通过 GitHub Releases 上传，不要直接进 Git 历史。

## 推送前检查

执行：

```bash
git status --short
git remote -v
```

可选密钥扫描：

```bash
git grep -n -E "ghp_|github_pat_|AKIA|AIza|sk-|BEGIN PRIVATE KEY"
```

如果命中了真实密钥，先停止推送并完成脱敏。

## 使用 `gh` 创建新的 GitHub 仓库

如果当前还没有远端：

```bash
gh repo create project-filesystem-platform --private --source . --remote origin --push
```

如果要创建公开仓库：

```bash
gh repo create project-filesystem-platform --public --source . --remote origin --push
```

如果 GitHub 上已经存在目标仓库：

```bash
git remote add origin https://github.com/<owner>/project-filesystem-platform.git
git push -u origin HEAD
```

## 离线包的发布方式

不要把以下大文件直接提交到 Git 仓库：

- `project-filesystem-platform-linux-arm64-offline.tar.gz`
- 前端 portable zip 或 7z 包

更合适的方式是：

1. 不把它们纳入 Git 历史
2. 创建 GitHub release
3. 把压缩包作为 release asset 上传

示例：

```bash
gh release create v0.1.0 dist/project-filesystem-platform-linux-arm64-offline.tar.gz --notes "Initial offline ARM64 bundle."
```

## 发布后检查

- 确认 GitHub 上默认分支已创建
- 确认 `.env` 没有被跟踪
- 确认 `dist/` 产物没有被跟踪
- 在 GitHub 网页端检查 README 和 runbook 展示是否正常
- 如果仓库是公开的，再确认文档中没有遗留私网 IP 或内部域名
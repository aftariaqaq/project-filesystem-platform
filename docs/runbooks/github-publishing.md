# GitHub Publishing

## Purpose

This runbook explains how to publish the repository to GitHub without committing deployment secrets, local archives, or generated artifacts.

## What Should Not Be Committed

Keep these out of the repository:

- `.env` and any machine-specific environment files
- offline delivery bundles under `dist/`
- ad hoc zip archives such as `docs.zip`
- frontend build outputs
- local credentials, API tokens, access keys, and private server IP notes

This repository already ignores the main generated artifact paths through `.gitignore`.

## Safe Defaults In Public Docs

Public-facing documentation should use:

- placeholder token values such as `replace-with-a-strong-control-token`
- placeholder MinIO credentials such as `replace-with-a-minio-password`
- generic local endpoints such as `http://127.0.0.1:9424`

Do not publish real production values in:

- `README.md`
- `README_ch.md`
- `docs/runbooks/*.md`
- `.env.example`

## Recommended Publish Flow

1. Review the working tree.
2. Confirm that no real credentials exist in tracked files.
3. Commit the sanitized source and documentation.
4. Create or connect a GitHub repository.
5. Push the branch.
6. Upload large offline bundles to GitHub Releases instead of committing them into Git history.

## Pre-Push Checks

Run:

```bash
git status --short
git remote -v
```

Optional secret scan:

```bash
git grep -n -E "ghp_|github_pat_|AKIA|AIza|sk-|BEGIN PRIVATE KEY"
```

If that command returns anything real, stop and sanitize before pushing.

## Create A New GitHub Repository With `gh`

If no remote exists yet:

```bash
gh repo create project-filesystem-platform --private --source . --remote origin --push
```

For a public repository:

```bash
gh repo create project-filesystem-platform --public --source . --remote origin --push
```

If the repository already exists on GitHub:

```bash
git remote add origin https://github.com/<owner>/project-filesystem-platform.git
git push -u origin HEAD
```

## Releases For Offline Packages

Do not commit large delivery archives like:

- `project-filesystem-platform-linux-arm64-offline.tar.gz`
- frontend portable zip or 7z packages

Instead:

1. keep them outside tracked Git history
2. create a GitHub release
3. upload the archives as release assets

Example:

```bash
gh release create v0.1.0 dist/project-filesystem-platform-linux-arm64-offline.tar.gz --notes "Initial offline ARM64 bundle."
```

## Post-Publish Checklist

- verify the default branch exists on GitHub
- confirm `.env` is not tracked
- confirm `dist/` artifacts are not tracked
- review README and runbooks from the GitHub web UI
- if the repo is public, confirm no private IPs or internal domain names remain in docs
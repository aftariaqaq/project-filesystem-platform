#!/bin/sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
DEPLOY_DIR="$ROOT_DIR/deploy/offline-arm64"
PACKAGE_DIR="$ROOT_DIR/dist/offline-arm64/package"
IMAGES_DIR="$PACKAGE_DIR/images"
ARCHIVE_PATH="$ROOT_DIR/dist/project-filesystem-platform-linux-arm64-offline.tar.gz"

rm -rf "$PACKAGE_DIR"
mkdir -p "$IMAGES_DIR"

docker buildx build --platform linux/arm64 -t project-filesystem-platform-api:offline-arm64 --load "$ROOT_DIR"
docker buildx build --platform linux/arm64 -t project-filesystem-platform-postgres:offline-arm64 --load -f "$DEPLOY_DIR/Dockerfile.postgres" "$ROOT_DIR"
docker buildx build --platform linux/arm64 -t project-filesystem-platform-minio:offline-arm64 --load -f "$DEPLOY_DIR/Dockerfile.minio" "$ROOT_DIR"

docker save -o "$IMAGES_DIR/project-filesystem-platform-api-offline-arm64.tar" project-filesystem-platform-api:offline-arm64
docker save -o "$IMAGES_DIR/project-filesystem-platform-postgres-offline-arm64.tar" project-filesystem-platform-postgres:offline-arm64
docker save -o "$IMAGES_DIR/project-filesystem-platform-minio-offline-arm64.tar" project-filesystem-platform-minio:offline-arm64

cp "$DEPLOY_DIR/docker-compose.yml" "$PACKAGE_DIR/docker-compose.yml"
cp "$DEPLOY_DIR/.env.example" "$PACKAGE_DIR/.env.example"
cp "$DEPLOY_DIR/start.sh" "$PACKAGE_DIR/start.sh"
cp "$DEPLOY_DIR/stop.sh" "$PACKAGE_DIR/stop.sh"
cp "$DEPLOY_DIR/load-images.sh" "$PACKAGE_DIR/load-images.sh"

chmod +x "$PACKAGE_DIR/start.sh" "$PACKAGE_DIR/stop.sh" "$PACKAGE_DIR/load-images.sh"

mkdir -p "$(dirname "$ARCHIVE_PATH")"
tar -czf "$ARCHIVE_PATH" -C "$PACKAGE_DIR" .
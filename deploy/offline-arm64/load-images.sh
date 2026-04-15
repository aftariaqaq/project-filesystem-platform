#!/bin/sh
set -eu

DIR=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
IMAGES_DIR="$DIR/images"

load_if_missing() {
  image_tag=$1
  tar_name=$2

  if docker image inspect "$image_tag" >/dev/null 2>&1; then
    return 0
  fi

  docker load -i "$IMAGES_DIR/$tar_name"
}

load_if_missing "project-filesystem-platform-api:offline-arm64" "project-filesystem-platform-api-offline-arm64.tar"
load_if_missing "project-filesystem-platform-postgres:offline-arm64" "project-filesystem-platform-postgres-offline-arm64.tar"
load_if_missing "project-filesystem-platform-minio:offline-arm64" "project-filesystem-platform-minio-offline-arm64.tar"
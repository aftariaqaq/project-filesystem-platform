#!/bin/sh
set -eu

DIR=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
cd "$DIR"

if [ ! -f .env ]; then
  cp .env.example .env
fi

mkdir -p data/postgres data/minio

./load-images.sh

docker compose --env-file .env up -d
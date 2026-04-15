#!/bin/sh
set -eu

DIR=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
cd "$DIR"

ENV_FILE=.env
if [ ! -f "$ENV_FILE" ]; then
  ENV_FILE=.env.example
fi

docker compose --env-file "$ENV_FILE" down
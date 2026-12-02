#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"
test -f .env || cp .env.example .env
docker compose --env-file .env -f deployments/docker-compose.yml up -d --build
docker compose --env-file .env -f deployments/docker-compose.yml ps

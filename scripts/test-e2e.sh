#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

if [[ "${SESSIONFORGE_DOCKER_E2E:-0}" == "1" ]]; then
  test -f .env || cp .env.example .env
  compose=(docker compose --env-file .env -f deployments/docker-compose.yml)
  "${compose[@]}" up -d --build
  cleanup() {
    if [[ "${SESSIONFORGE_DOCKER_E2E_KEEP_STACK:-0}" != "1" ]]; then
      "${compose[@]}" down
    fi
  }
  trap cleanup EXIT

  "${compose[@]}" restart matchmaking session
  sleep 5
  "${compose[@]}" ps

  export SESSIONFORGE_READINESS_INTEGRATION=1
  export SESSIONFORGE_COOP_DUNGEON_INTEGRATION=1
  export SESSIONFORGE_GATEWAY_URL="${SESSIONFORGE_GATEWAY_URL:-http://127.0.0.1:8080}"
  export SESSIONFORGE_SESSION_URL="${SESSIONFORGE_SESSION_URL:-ws://127.0.0.1:9000}"
  if [[ -z "${DATABASE_URL:-}" ]]; then
    postgres_port="${POSTGRES_PORT:-5432}"
    export DATABASE_URL="postgres://sessionforge:sessionforge_dev_only@127.0.0.1:${postgres_port}/sessionforge?sslmode=disable"
  fi
  go test ./tests/integration -run 'TestServiceReadinessEndpoints|TestDockerCoOpDungeonFlow' -count=1 -v
fi

if [[ -d "$root_dir/.cargo-home" ]]; then
  export CARGO_HOME="$root_dir/.cargo-home"
  cargo_test_args=(--offline)
else
  cargo_test_args=()
fi
cargo test -p sessionforge-headless-client --test co_op_dungeon "${cargo_test_args[@]}"

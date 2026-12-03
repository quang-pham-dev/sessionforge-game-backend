#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
archive_dir="$(mktemp -d)"
trap 'rm -rf "$archive_dir"' EXIT

echo "Verifying release artifact from git tree HEAD"
git -C "$root_dir" archive HEAD | tar -x -C "$archive_dir"
for required_file in go.mod Cargo.lock CHANGELOG.md; do
  if [[ ! -f "$archive_dir/$required_file" ]]; then
    echo "release artifact is missing $required_file; commit the release files before running this check" >&2
    exit 1
  fi
done

(
  cd "$archive_dir"
  unset SESSIONFORGE_COOP_DUNGEON_INTEGRATION \
    SESSIONFORGE_KAFKA_INTEGRATION \
    SESSIONFORGE_POSTGRES_INTEGRATION \
    SESSIONFORGE_READINESS_INTEGRATION \
    SESSIONFORGE_RUST_KAFKA_INTEGRATION \
    SESSIONFORGE_SERVICE_FLOW_INTEGRATION \
    SESSIONFORGE_ROOM_LOAD_INTEGRATION
  GOMODCACHE="${GOMODCACHE:-$archive_dir/.go-mod-cache}" \
  GOCACHE="${GOCACHE:-$archive_dir/.go-build-cache}" \
  go test ./...
  CARGO_HOME="${CARGO_HOME:-$archive_dir/.cargo-home}" cargo test --workspace --locked
)

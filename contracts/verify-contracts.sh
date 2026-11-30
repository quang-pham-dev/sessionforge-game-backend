#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

test -f contracts/buf.yaml
test -f contracts/buf.gen.yaml
test -d contracts/proto/sessionforge/common/v1
test -d contracts/proto/sessionforge/auth/v1
test -d contracts/proto/sessionforge/matchmaking/v1
test -d contracts/proto/sessionforge/session/v1
test -d contracts/proto/sessionforge/events/v1

scripts/check-generated.sh

test -f internal/go/contracts/sessionforge/common/v1/common.pb.go
test -f internal/go/contracts/sessionforge/auth/v1/auth.pb.go
test -f internal/go/contracts/sessionforge/matchmaking/v1/matchmaking.pb.go
test -f internal/go/contracts/sessionforge/session/v1/session.pb.go
test -f internal/go/contracts/sessionforge/events/v1/dungeon_events.pb.go

CARGO_HOME="${CARGO_HOME:-/tmp/sessionforge-cargo-home}" \
RUSTUP_HOME="${RUSTUP_HOME:-/tmp/sessionforge-rustup-home}" \
cargo test -p sessionforge-contracts

echo "contract verification passed"

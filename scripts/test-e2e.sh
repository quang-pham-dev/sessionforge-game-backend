#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"
if [[ -d "$root_dir/.cargo-home" ]]; then
  export CARGO_HOME="$root_dir/.cargo-home"
fi
cargo test -p sessionforge-headless-client --test co_op_dungeon --offline

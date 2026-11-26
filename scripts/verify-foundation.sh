#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

required_files=(
  ".gitignore"
  "LICENSE"
  "README.md"
  "CONTRIBUTING.md"
  "CODE_OF_CONDUCT.md"
  "SECURITY.md"
  "go.mod"
  "Cargo.toml"
  "rust-toolchain.toml"
  "Makefile"
  "cmd/go-gateway/main.go"
  "services/rust/matchmaking/src/main.rs"
  "services/rust/session/src/main.rs"
  "services/rust/headless-client/src/main.rs"
  "deployments/docker-compose.yml"
  ".env.example"
)

for file in "${required_files[@]}"; do
  test -f "$file" || { echo "missing required file: $file" >&2; exit 1; }
done

grep -q '^module github.com/xrekson/game$' go.mod
grep -q '^members = ' Cargo.toml
grep -q '^channel = "stable"$' rust-toolchain.toml
grep -q '^services:$' deployments/docker-compose.yml
grep -q '^POSTGRES_PASSWORD=' .env.example
grep -q '^REDIS_URL=' .env.example
grep -q '^KAFKA_BROKERS=' .env.example

if rg -n --hidden --glob '!.git/**' --glob '!docs/**' \
  'AKIA[0-9A-Z]{16}|-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----|ghp_[A-Za-z0-9]{20,}' .; then
  echo "possible secret pattern found" >&2
  exit 1
fi

if git ls-files | rg -n '(^|/)(\.env|.*\.log)$|(^|/)target/|(^|/)bin/'; then
  echo "ignored artifact is tracked" >&2
  exit 1
fi

echo "foundation verification passed"

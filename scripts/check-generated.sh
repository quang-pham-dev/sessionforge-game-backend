#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

command -v buf >/dev/null || { echo "buf is required" >&2; exit 1; }
command -v protoc-gen-go >/dev/null || { echo "protoc-gen-go is required" >&2; exit 1; }
command -v protoc-gen-go-grpc >/dev/null || { echo "protoc-gen-go-grpc is required" >&2; exit 1; }

buf lint contracts
buf generate --template contracts/buf.gen.yaml contracts

if ! git diff --quiet HEAD -- internal/go/contracts; then
  echo "generated Go contract output is out of date; run buf generate and commit the result" >&2
  git diff -- internal/go/contracts >&2
  exit 1
fi

echo "generated contract output is reproducible"

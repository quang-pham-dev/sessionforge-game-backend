# Development Setup

**Status:** Implemented

## Prerequisites

| Tool | Required Version | Purpose |
| --- | --- | --- |
| **Go** | `1.26+` (pinned in [`go.mod`](../../go.mod)) | Go platform services, integration tests, load tests |
| **Rust** | `stable` with `rustfmt` & `clippy` ([`rust-toolchain.toml`](../../rust-toolchain.toml)) | Matchmaking, session, headless client, `GameMode` crates |
| **Docker & Docker Compose** | v2+ | Optional for unit/headless tests; required for full local stack and Docker integration suites |
| **Buf & protoc plugins** | Buf `1.50.0`, `protoc-gen-go@v1.36.10`, `protoc-gen-go-grpc@v1.5.1` | Required only when editing `.proto` contracts |

## Environment Configuration

Copy the local development template before starting Docker Compose:

```bash
cp .env.example .env
```

Never commit `.env` or use real production secrets locally. Key local defaults in [`.env.example`](../../.env.example):

- `DATABASE_URL` — PostgreSQL connection string (`postgres://sessionforge:sessionforge_dev_only@localhost:5432/sessionforge?sslmode=disable`)
- `REDIS_URL` — Redis URL (`redis://localhost:6379`)
- `KAFKA_BROKERS` — Kafka bootstrap address (`localhost:9092`)
- `SESSIONFORGE_JWT_SECRET` — HS256 signing secret (**minimum 32 bytes**)
- `GATEWAY_HTTP_PORT` (`8080`), `IDENTITY_HTTP_PORT` (`8081`)
- `IDENTITY_GRPC_ADDR` (`localhost:7001`), `MATCHMAKING_GRPC_ADDR` (`localhost:7002`), `SESSION_GRPC_ADDR` (`localhost:7003`)

## Supported Local Workflows

### Fast Offline Loop (No Docker Required)

```bash
make test       # Go unit tests + Rust workspace tests
make test-e2e   # Deterministic headless co-op dungeon scenario
make format     # gofmt + cargo fmt --all
```

### Full Docker Compose Stack

```bash
./scripts/start-dev.sh   # Copies .env if missing, builds & starts all services
make readiness           # Shows Compose service health status
make test-e2e-docker     # Runs readiness + Docker co-op E2E + headless suite
./scripts/stop-dev.sh    # Stops and cleans up the Compose stack
```

### Infrastructure-Only Start/Stop

If you prefer running Go/Rust binaries directly on your host against Dockerized dependencies:

```bash
make infra-up
make readiness
make infra-down
```

## Makefile & Script Reference

| Command | Infrastructure Needed | Description |
| --- | --- | --- |
| `make test` | None | Runs `go test ./...` and `cargo test --workspace` |
| `make test-e2e` | None | Runs `./scripts/test-e2e.sh` (deterministic headless co-op dungeon) |
| `make test-e2e-docker` | Docker | Runs full Compose readiness + Docker co-op dungeon + headless scenario |
| `make format` | None | Formats all Go and Rust source files |
| `make bench-session` | None | Runs in-process Rust session latency benchmark |
| `make bench-matchmaking` | None | Runs in-process Rust matchmaking latency benchmark |
| `./scripts/start-dev.sh` | Docker | Builds and starts the full local Compose stack |
| `./scripts/stop-dev.sh` | Docker | Tears down the local Compose stack |
| `./scripts/check-generated.sh` | Buf + Go plugins | Verifies committed Go protobuf stubs are up to date |
| `./contracts/verify-contracts.sh` | Buf | Lints `.proto` contracts under `contracts/` |

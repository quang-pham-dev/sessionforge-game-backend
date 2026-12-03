# Testing Strategy

**Status:** Implemented

SessionForge separates fast, deterministic offline tests from infrastructure-backed integration suites so contributors can iterate quickly while still verifying real PostgreSQL, Redis, Kafka, and WebSocket behavior.

## Test Pyramid & Command Matrix

### 1. Offline Tests (No Docker Required)

| Suite | Command | What It Verifies |
| --- | --- | --- |
| Go unit & component tests | `go test ./...` | Gateway HTTP/rate-limit, Identity JWT/revocation, Progression/Economy logic, Event deduplication/retry fakes, Observability |
| Go static analysis | `go vet ./...` | Static correctness checks |
| Rust workspace tests | `cargo test --workspace` | `game-runtime` registry & replay hashing, `dungeon-mode` & `example-mode` determinism, matchmaking queue, session room lifecycle, WebSocket frames, reconnect |
| Rust lint & format | `cargo fmt --all -- --check && cargo clippy --workspace --all-targets -- -D warnings` | Code formatting and zero-warning clippy hygiene |
| Deterministic headless E2E | `make test-e2e` | Two-player register → room → commands → reconnect → terminal result, 4-player cap, invalid-command rejection, 100 room transitions < 1s |
| In-process benchmarks | `make bench-session` / `make bench-matchmaking` | Session command-to-snapshot, tick, reconnect, and matchmaking enqueue/assign latency |

### 2. Docker-Backed Integration & E2E Tests (Opt-In)

Start the local stack first (`./scripts/start-dev.sh`) or use `make test-e2e-docker` to automate startup and cleanup.

| Suite | Command | Required Dependencies |
| --- | --- | --- |
| Full Docker E2E flow | `make test-e2e-docker` | Full Compose stack (stops stack on exit unless `SESSIONFORGE_DOCKER_E2E_KEEP_STACK=1`) |
| Service readiness endpoints | `SESSIONFORGE_READINESS_INTEGRATION=1 go test ./tests/integration -run TestServiceReadinessEndpoints -count=1 -v` | Compose Go services |
| Docker co-op dungeon flow | `SESSIONFORGE_COOP_DUNGEON_INTEGRATION=1 go test ./tests/integration -run TestDockerCoOpDungeonFlow -count=1 -v` | Full Compose stack (`ws://127.0.0.1:9000`, Gateway, Postgres, Redis, Kafka) |
| Kafka exactly-once results | `KAFKA_BROKERS=localhost:9092 SESSIONFORGE_KAFKA_INTEGRATION=1 go test ./tests/integration -run TestKafkaResultsAreAppliedExactlyOnceAcrossDuplicateDelivery -count=1 -v` | Kafka + PostgreSQL |
| Docker room load test | `SESSIONFORGE_ROOM_LOAD_INTEGRATION=1 SESSIONFORGE_ROOM_LOAD_ROOMS=8 SESSIONFORGE_AUTH_RATE_LIMIT=32 go test ./tests/load -run TestDockerRoomLoad -count=1 -v` | Full Compose stack (with matching `SESSIONFORGE_AUTH_RATE_LIMIT`) |

### 3. Security & Contract Checks (Run in CI)

```bash
./scripts/check-generated.sh
./contracts/verify-contracts.sh
cargo deny check licenses advisories bans sources
```

## Verification Principles

- **Compilation is not runtime proof:** Never claim database, Redis, Kafka, or WebSocket readiness from unit tests alone.
- **Explicit infrastructure boundaries:** Integration tests must fail readiness clearly when dependencies are misconfigured rather than silently skipping a broken check.
- **Report unverified checks:** If an environment lacks Docker or network access, explicitly report which checks ran and which were skipped in your PR description.

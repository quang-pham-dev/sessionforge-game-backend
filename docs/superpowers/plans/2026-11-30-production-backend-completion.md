# SessionForge Production Backend Completion Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn the completed SessionForge MVP foundation and deterministic vertical slice into a runnable, observable, secure, and provider-backed open-source multiplayer game backend framework.

**Architecture:** Preserve the current split: Go owns identity and durable business state; Rust owns matchmaking, authoritative rooms, realtime transport, and game modes. Use PostgreSQL for durable state, Redis for ephemeral coordination, Kafka for versioned terminal events, and WebSocket for realtime client traffic. Keep domain logic provider-neutral behind interfaces so unit tests remain fast and infrastructure tests prove the real adapters.

**Tech Stack:** Go 1.26+, Rust stable, protobuf/Buf, PostgreSQL, Redis, Kafka, WebSocket, Docker Compose, GitHub Actions, structured logging, metrics, and OpenTelemetry-compatible tracing boundaries.

**Baseline:** `docs/superpowers/plans/2026-11-26-coop-dungeon-mvp.md` with Tasks 1–9 complete. Existing implementation is the starting point, not a clean-room rewrite.

**Specs:**
- `docs/prd.md`
- `docs/superpowers/specs/2026-11-26-multiplayer-game-backend-design.md`
- `docs/architecture/README.md`
- `docs/development/game-mode-guide.md`

## Global Constraints

- Preserve the authoritative, room-based two-to-four-player model.
- Go owns identity, progression, economy, inventory, and durable result processing.
- Rust owns matchmaking, room state, authoritative ticks, command validation, snapshots, reconnect, and `GameMode` execution.
- Clients submit commands; clients never submit authoritative positions, damage, rewards, or outcomes.
- Kafka is for durable domain events, never per-tick movement or snapshot synchronization.
- No service reads another service's database tables.
- All event consumers must be idempotent under redelivery and restart.
- PostgreSQL, Redis, and Kafka remain the required infrastructure dependencies.
- Production secrets must come from environment or a secret manager; no real credentials may enter Git.
- Every task must use TDD for behavior changes and finish with focused verification before commit.
- Existing user changes in `docs/superpowers/plans/2026-11-26-coop-dungeon-mvp.md` and `scripts/verify-foundation.sh` must remain untouched unless explicitly included in a later task.

## Current Progress

| Area | Current state | Completion view |
| --- | --- | ---: |
| Documentation and agent harness | English docs, Codex/Claude workflows, ADRs, runbooks, CI baseline | Complete |
| Contracts | Buf lint, generated Go/Rust output, versioned event messages | Complete |
| Go auth | Local HTTP flow, JWT, password hashing, memory repository, PostgreSQL boundary | MVP complete; production wiring pending |
| Rust game runtime | Deterministic `GameMode` and dungeon mode | MVP complete |
| Rust session | Room state, actor loop, reconnect model, bounded queues, protocol types | Core complete; real WebSocket transport pending |
| Rust matchmaking | Idempotent queue, fake Redis, assignment semantics | Core complete; real Redis adapter pending |
| Durable events | Stable event IDs, dedup, retry/DLQ boundary, SQL transaction boundary | Core complete; real Kafka consumer/producer pending |
| Vertical slice | Offline headless scenario and local tests | Complete as a harness; Docker-backed E2E pending |
| Production operations | CI and Compose dependencies exist | Service deployment, telemetry, and failure testing pending |

## Review Focus

- A client sends an invalid WebSocket frame or command: the server returns a versioned error and authoritative state remains unchanged.
- Redis, PostgreSQL, or Kafka becomes unavailable during normal traffic: readiness fails accurately and in-flight state is not silently lost.
- A service restarts after accepting a request or event: idempotency keys and processed-event records prevent duplicate side effects.
- A client reconnects with an invalid, expired, or previously rotated token: access is rejected without exposing room state.
- A slow or malicious client attempts to exhaust memory: bounded queues, frame limits, rate limits, and disconnect policy protect the room.

## Target Repository Areas

```text
sessionforge/
├── cmd/go-gateway/                 # HTTP edge and service wiring
├── cmd/go-identity/                # Identity process
├── cmd/go-progression/             # Durable event consumer and queries
├── cmd/go-economy/                 # Durable rewards/wallet process
├── internal/go/identity/           # Identity domain and repositories
├── internal/go/events/             # Event adapters, processor, DLQ
├── internal/go/observability/      # Logs, metrics, tracing seams
├── services/rust/matchmaking/      # Redis-backed queue process
├── services/rust/session/          # WebSocket and room process
├── services/rust/headless-client/  # Black-box scenarios
├── crates/game-runtime/            # Shared GameMode contracts
├── crates/dungeon-mode/            # Example authoritative mode
├── contracts/proto/                # Versioned public contracts
├── migrations/postgres/            # Durable schema migrations
├── deployments/                    # Compose and deployment profiles
├── tests/integration/              # Real dependency integration tests
└── benchmarks/                     # Load and latency scenarios
```

## Execution Order

Tasks 1–3 establish reproducible dependencies and real persistence. Tasks 4–6
make realtime and event transport runnable. Tasks 7–9 harden security and
operations. Tasks 10–12 prove production behavior and improve framework
extensibility. Do not start a later task when its required provider boundary
from an earlier task is still unverified.

### Task 1: Reproducible dependency and contract baseline

**Priority:** P0

**Files:**
- Modify: `go.mod`, `go.sum`, `Cargo.toml`, `Cargo.lock`
- Modify: `contracts/buf.gen.yaml`, `contracts/verify-contracts.sh`
- Create: `scripts/check-generated.sh`
- Modify: `.github/workflows/ci.yml`

**Produces:** A clean checkout can resolve Go/Rust dependencies, regenerate contracts, and verify that generated output is reproducible.

- [ ] Choose and pin compatible versions for `grpc-go`, `protobuf`, PostgreSQL, Redis, Kafka, and WebSocket libraries.
- [ ] Run `go mod tidy` with network access and commit `go.sum`; verify generated Go stubs compile with the pinned runtime.
- [ ] Add Rust dependency lock verification and avoid modifying generated files during verification.
- [ ] Make `scripts/check-generated.sh` run Buf lint/generate, compare generated output, and fail on drift.
- [ ] Run the failing baseline check first, then make it pass.
- [ ] Verify with `go test ./...`, `cargo test --workspace`, `cargo fmt --all -- --check`, `cargo clippy --workspace --all-targets -- -D warnings`, and `scripts/check-generated.sh`.
- [ ] Commit: `chore: pin backend dependencies and generated contracts`.

### Task 2: Production PostgreSQL identity and durable repositories

**Priority:** P0

**Files:**
- Modify: `cmd/go-identity/main.go`, `cmd/go-gateway/main.go`
- Modify: `internal/go/identity/identity.go`
- Create: `internal/go/identity/postgres_repository.go` tests
- Create: `internal/go/database/pool.go`, `internal/go/database/migrations.go`
- Modify: `migrations/postgres/001_identity.sql`, `migrations/postgres/002_progression_economy.sql`
- Create: `tests/integration/postgres_identity_test.go`

**Interfaces:**
- `NewPostgresRepository(db *sql.DB) identity.Repository`
- `OpenPostgres(ctx context.Context, config Config) (*sql.DB, error)`
- `RunMigrations(ctx context.Context, db *sql.DB) error`

- [ ] Define environment-driven database configuration and connection-pool limits.
- [ ] Wire production bootstrap to PostgreSQL repositories; keep memory repositories only for explicit local test mode.
- [ ] Add migration locking/order validation and fail startup when required migrations are unavailable.
- [ ] Add PostgreSQL integration coverage for registration, duplicate email, login, and transaction rollback.
- [ ] Verify no service imports or queries another service's tables.
- [ ] Commit: `feat: wire postgres identity and durable repositories`.

### Task 3: Real Redis matchmaking adapter

**Priority:** P0

**Files:**
- Modify: `services/rust/matchmaking/Cargo.toml`
- Modify: `services/rust/matchmaking/src/redis_store.rs`, `src/queue.rs`, `src/health.rs`, `src/main.rs`
- Create: `services/rust/matchmaking/tests/redis_integration.rs`
- Modify: `deployments/docker-compose.yml`

**Interfaces:**
- Preserve `RedisStore` semantics for `set`, `get`, and `delete`; extend it with atomic claim/remove operations where required.
- `Matchmaking<S: RedisStore>` remains testable with `FakeRedisStore`.

- [ ] Add a pinned Redis client and connection-pool configuration.
- [ ] Implement TTL-preserving ticket records, player active-ticket uniqueness, and atomic assignment claims.
- [ ] Define behavior for Redis timeout, reconnect, partial assignment, and expired tickets.
- [ ] Add Docker-backed tests for duplicate enqueue, concurrent enqueue, cancellation, TTL expiry, and four-player assignment.
- [ ] Add readiness output that distinguishes process liveness from Redis availability.
- [ ] Commit: `feat: add redis-backed matchmaking`.

### Task 4: Real Rust session WebSocket transport

**Priority:** P0

**Files:**
- Modify: `services/rust/session/Cargo.toml`, `src/main.rs`, `src/protocol.rs`, `src/connection.rs`, `src/room.rs`
- Create: `services/rust/session/src/server.rs`, `src/config.rs`
- Create: `services/rust/session/tests/websocket_protocol.rs`

**Interfaces:**
- WebSocket frame mapping must consume versioned session contracts and produce `ServerMessage` values without moving authoritative state into the transport layer.
- Room mutation remains serialized through the `RoomActor` authoritative loop.

- [ ] Add the pinned async runtime and WebSocket server dependency.
- [ ] Implement handshake, authentication context, join, command, snapshot, ping/pong, reconnect, and close frames.
- [ ] Enforce maximum frame size, queue capacity, per-connection rate limits, and slow-client disconnect behavior.
- [ ] Map invalid frames and domain errors to stable protocol error codes without leaking internals.
- [ ] Add real client/server tests for join, invalid command, snapshot delivery, reconnect, terminal event once, and close.
- [ ] Commit: `feat: expose authoritative session websocket`.

### Task 5: Service-to-service networking and gateway integration

**Priority:** P0

**Files:**
- Modify: `cmd/go-gateway/main.go`, `cmd/go-identity/main.go`
- Modify: `services/rust/matchmaking/src/main.rs`, `services/rust/session/src/main.rs`
- Create: `internal/go/clients/identity.go`, `internal/go/clients/matchmaking.go`, `internal/go/clients/session.go`
- Modify: `deployments/docker-compose.yml`, `.env.example`
- Create: `tests/integration/service_flow_test.go`

- [ ] Define internal service addresses, deadlines, retry budgets, and correlation metadata.
- [ ] Wire gateway register/login and matchmaking/session calls to real service endpoints.
- [ ] Define fail-closed behavior when downstream services are unavailable.
- [ ] Add Compose services, health checks, dependency ordering, and non-secret development configuration.
- [ ] Test the full request flow across separate processes, not only in-process fakes.
- [ ] Commit: `feat: wire distributed service flow`.

### Task 6: Real Kafka event publication and consumption

**Priority:** P0

**Files:**
- Modify: `internal/go/events/message_bus.go`, `postgres_store.go`, `processor.go`
- Create: `internal/go/events/kafka_bus.go`, `consumer_config.go`
- Modify: `services/rust/session/src/events.rs`
- Modify: `cmd/go-progression/main.go`, `cmd/go-economy/main.go`
- Create: `tests/integration/kafka_results_test.go`
- Modify: `deployments/docker-compose.yml`

- [ ] Implement Kafka producer/consumer adapters with explicit topic names, consumer groups, offsets, and delivery timeouts.
- [ ] Publish exactly one logical terminal event per room using `room_id:terminal:v1` or the approved stable ID rule.
- [ ] Implement retry topics, dead-letter topics, malformed payload handling, and bounded retry counts.
- [ ] Preserve the PostgreSQL processed-event insert and reward/progression updates in one transaction.
- [ ] Test duplicate delivery, consumer restart, offset replay, transaction rollback, poison messages, and DLQ recovery.
- [ ] Commit: `feat: add kafka result pipeline`.

### Task 7: Authentication and abuse-resistance hardening

**Priority:** P1

**Files:**
- Modify: `internal/go/identity/identity.go`, `internal/go/gateway/http.go`
- Create: `internal/go/auth/revocation.go`, `internal/go/gateway/ratelimit.go`
- Modify: `migrations/postgres/001_identity.sql`
- Create: `internal/go/gateway/security_test.go`
- Modify: `SECURITY.md`, `docs/runbooks/authentication.md`

- [ ] Decide and document access-token, refresh-token, revocation, and key-rotation policy.
- [ ] Use a production-reviewed password hashing configuration and constant-time credential comparison.
- [ ] Add register/login rate limits, request body limits, input validation, and generic authentication errors.
- [ ] Reject expired, revoked, wrong-audience, wrong-issuer, and malformed tokens.
- [ ] Add tests for token rotation, revocation, brute-force throttling, oversized payloads, and secret misconfiguration.
- [ ] Commit: `feat: harden authentication and abuse controls`.

### Task 8: Observability, health, and graceful lifecycle

**Priority:** P1

**Files:**
- Create: `internal/go/observability/...`
- Create: `services/rust/session/src/observability.rs`
- Create: `services/rust/matchmaking/src/observability.rs`
- Modify: all service `main` entrypoints and health modules
- Modify: `deployments/docker-compose.yml`
- Create: `tests/integration/readiness_test.go`

- [x] Define structured log fields: request ID, player ID, room ID, ticket ID, event ID, service, and protocol version.
- [x] Add metrics for request latency, command rejection, room tick duration, queue depth, reconnects, event lag, and dependency errors.
- [x] Add trace propagation boundaries without coupling domain code to one vendor.
- [x] Implement `/health/live` and `/health/ready` behavior for every process.
- [x] Add graceful shutdown, drain timeout, and room/event completion policy.
- [x] Test dependency failure and shutdown behavior explicitly.
- [x] Commit: `feat: add service observability and lifecycle controls`.

### Task 9: Docker-backed vertical integration test

**Priority:** P1

**Files:**
- Modify: `deployments/docker-compose.yml`, `scripts/start-dev.sh`, `scripts/stop-dev.sh`, `scripts/test-e2e.sh`
- Create: `tests/integration/co_op_dungeon_test.go` or an equivalent real-process harness
- Modify: `README.md`, `docs/runbooks/local-development.md`

- [x] Start PostgreSQL, Redis, Kafka, and all application services from a clean environment.
- [x] Register and login two players through the gateway.
- [x] Enqueue both players, assign a room, join through WebSocket, send movement/combat commands, and validate snapshots.
- [x] Disconnect/reconnect one player and validate latest-snapshot recovery.
- [x] Complete the dungeon and verify one Kafka event plus durable PostgreSQL reward/progression state.
- [x] Run a four-player capacity path and an invalid-command state-integrity path.
- [x] Ensure cleanup is deterministic on success and failure.
- [x] Commit: `test: add docker-backed multiplayer integration flow`.

### Task 10: Performance and failure testing

**Priority:** P1

**Files:**
- Create: `benchmarks/session_load.rs`, `benchmarks/matchmaking_load.rs`
- Create: `tests/load/room_load_test.go`
- Create: `docs/operations/performance-baseline.md`
- Modify: `README.md`, `Makefile`

- [x] Define baseline hardware, player counts, room counts, tick rate, snapshot size, and success thresholds.
- [x] Measure p50/p95/p99 command-to-snapshot latency and room tick duration.
- [x] Test slow clients, reconnect storms, duplicate events, and Redis/Kafka/PostgreSQL failure paths.
- [ ] Measure service-level Redis command latency, Kafka consumer lag, and PostgreSQL lock/query contention under production-scale load.
- [x] Add memory/CPU limits and identify backpressure or queue saturation behavior.
- [x] Document results and separate measured numbers from targets.
- [x] Commit: `test: add multiplayer performance baselines`.

### Task 11: GameMode framework and gameplay depth

**Priority:** P2

**Files:**
- Modify: `crates/game-runtime/src/lib.rs`
- Modify: `crates/dungeon-mode/src/lib.rs`
- Create: `crates/game-runtime/src/registry.rs`
- Create: `crates/example-mode/`
- Modify: `docs/development/game-mode-guide.md`
- Create: replay/determinism tests for each mode

- [x] Add mode metadata, configuration, registry, and version compatibility rules.
- [x] Expand dungeon rules with spatial combat, multiple enemies, player death, party wipe, cooldowns, and deterministic loot.
- [x] Add a second minimal example mode to prove the framework is reusable beyond dungeon gameplay.
- [x] Define replay input format and deterministic state hash checks.
- [x] Document how contributors add a mode without changing session infrastructure.
- [x] Commit: `feat: expand reusable gamemode framework`.

### Task 12: Release, deployment, and contributor maturity

**Priority:** P2

**Files:**
- Create: `.github/workflows/release.yml`, `.github/dependabot.yml`
- Create: `deployments/production/` reference manifests
- Create: `docs/operations/deployment.md`, `docs/operations/disaster-recovery.md`
- Modify: `README.md`, `CONTRIBUTING.md`, `SECURITY.md`
- Create: `CHANGELOG.md`

- [x] Add semantic versioning, changelog automation, container image publishing, and release provenance.
- [x] Add dependency, license, secret, and container scanning.
- [x] Document production topology, secret management, scaling, backups, restore, and rollback.
- [x] Add contributor labels, good-first-issue guidance, and a new-game-mode tutorial.
- [x] Run a clean-clone verification from the release artifact.
- [x] Commit: `chore: prepare production release workflow`.

## Completion Criteria

This plan is complete when all of the following are true:

- A clean checkout can resolve dependencies and pass the full CI workflow.
- Docker Compose starts all required infrastructure and application processes.
- A real client can register, matchmake, join a room over WebSocket, send validated commands, reconnect, and receive snapshots.
- A completed room publishes one versioned terminal event and durable processing applies progression/rewards exactly once.
- Readiness, logs, metrics, shutdown, retries, and failure behavior are documented and tested.
- At least one additional `GameMode` can be added without changing the session transport or matchmaking infrastructure.
- The repository has a reproducible release and contributor workflow.

## Review Questions

Before implementation, review these decisions:

1. Which concrete Go libraries should be pinned for PostgreSQL, Kafka, Redis, and WebSocket clients?
2. Should the first production deployment target Docker Compose only, or should this plan include Kubernetes manifests now?
3. What latency and concurrency targets should define success for the first public benchmark?
4. Should refresh-token/revocation support be part of the next milestone or follow the first real multiplayer deployment?
5. Should the next execution use native inline implementation or subagent-driven implementation with review gates per task?

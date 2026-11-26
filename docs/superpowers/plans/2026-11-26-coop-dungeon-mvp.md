# Co-op Dungeon MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build the first runnable vertical slice of the open-source Go + Rust authoritative multiplayer backend for a two-to-four-player co-op dungeon room.

**Architecture:** Use a monorepo with one Go module (`github.com/xrekson/game`) for the gateway and durable platform services and one Rust Cargo workspace for matchmaking, realtime sessions, the `GameMode` runtime, and the headless client. REST and platform RPCs enter through the Go gateway; realtime WebSocket traffic terminates at the Rust session service. PostgreSQL owns durable state, Redis owns ephemeral coordination, and Kafka carries versioned domain events.

**Tech Stack:** Go 1.26+, Rust stable, gRPC/protobuf, Gin or net/http gateway, Tokio, Axum WebSocket, PostgreSQL, Redis, Kafka, Docker Compose, and a headless Rust client.

**PRD:** `docs/prd.md`

**Spec:** `docs/superpowers/specs/2026-11-26-multiplayer-game-backend-design.md`

## Global Constraints

- The first gameplay vertical slice is an authoritative, room-based co-op dungeon for two to four players.
- Go owns identity, player/progression, economy/inventory, and durable result processing.
- Rust owns matchmaking, active room state, authoritative ticks, command validation, snapshots, reconnect, and the `GameMode` adapter.
- WebSocket is the first realtime transport; the session protocol must remain transport-independent.
- PostgreSQL, Redis, and Kafka are the only required infrastructure services for the MVP.
- Clients submit commands/inputs, never authoritative positions, damage, rewards, or outcomes.
- Kafka is not used for per-tick movement or snapshot synchronization.
- No service reads another service's database tables.
- Event consumers must be idempotent under Kafka redelivery.
- The repository is licensed Apache-2.0 and must not commit real secrets.
- Every task ends with a focused test or verification command before moving on.

## Review Focus

- A client sends impossible movement or combat values: the Rust `GameMode` rejects the command and the authoritative state does not change.
- A player reconnects after missing snapshots: the session returns the latest valid snapshot without duplicating the player.
- A dungeon result event is delivered twice: Go applies the reward exactly once.
- A room reaches capacity or a matchmaking request is duplicated: no room contains more than four players and no player is assigned twice.
- PostgreSQL, Redis, or Kafka is unavailable: services fail readiness clearly and do not report false healthy state.

## Repository layout

```text
game/
├── cmd/go-gateway/
├── cmd/go-identity/
├── cmd/go-progression/
├── cmd/go-economy/
├── internal/go/...
├── services/rust/matchmaking/
├── services/rust/session/
├── services/rust/headless-client/
├── crates/game-runtime/
├── crates/dungeon-mode/
├── contracts/proto/
├── migrations/postgres/
├── deployments/docker-compose.yml
├── scripts/
├── docs/
├── go.mod
├── Cargo.toml
└── Makefile
```

The Go services share one module but have separate `cmd` entrypoints and
domain-owned internal packages. Rust services share one Cargo workspace and
reuse focused crates rather than copying protocol or runtime code.

### Task 1: Repository foundation and contributor quick start

**Files:**
- Create: `.gitignore`, `LICENSE`, `README.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`
- Create: `go.mod`, `Cargo.toml`, `rust-toolchain.toml`, `Makefile`
- Create: `cmd/go-gateway/main.go`, `services/rust/matchmaking/src/main.rs`, `services/rust/session/src/main.rs`, `services/rust/headless-client/src/main.rs`
- Create: `deployments/docker-compose.yml`, `.env.example`
- Test: `scripts/verify-foundation.sh`

**Interfaces:**
- Produces the monorepo layout, toolchain declarations, safe configuration template, and no-op service binaries that later tasks replace.

- [ ] Add the Apache-2.0 license and governance/security documents.
- [ ] Add one Go module and one Cargo workspace; do not create a Go module per service.
- [ ] Add a Docker Compose profile containing PostgreSQL, Redis, and Kafka with development-only credentials from `.env.example`.
- [ ] Add `make check-foundation` that verifies required files, parses both manifests, and rejects tracked log/secrets patterns.
- [ ] Run `make check-foundation`; expected: PASS without requiring application services.

### Task 2: Versioned protobuf and event contracts

**Files:**
- Create: `contracts/proto/common/v1/common.proto`
- Create: `contracts/proto/auth/v1/auth.proto`
- Create: `contracts/proto/matchmaking/v1/matchmaking.proto`
- Create: `contracts/proto/session/v1/session.proto`
- Create: `contracts/proto/events/v1/dungeon_events.proto`
- Create: `contracts/buf.yaml`, `contracts/buf.gen.yaml`
- Create: generated Go and Rust contract packages under `internal/go/contracts` and `crates/contracts`
- Test: `contracts/proto/*_test` or generation verification script

**Interfaces:**
- Produces `MatchmakingService`, `SessionService`, `GameCommand`, `GameSnapshot`, `DungeonCompleted`, and `DungeonFailed` contracts with explicit versioned package names.

- [ ] Define request IDs, player IDs, room IDs, event IDs, timestamps, and protocol version fields.
- [ ] Define commands separately from authoritative state and result events.
- [ ] Define a result event with a stable event ID so consumers can deduplicate it.
- [ ] Configure deterministic generation for Go and Rust.
- [ ] Run the generation/check command; expected: generated output is reproducible and the repository is clean after regeneration.

### Task 3: Go gateway and local identity flow

**Files:**
- Modify: `cmd/go-gateway/main.go`
- Create: `cmd/go-identity/main.go`
- Create: `internal/go/gateway/...`, `internal/go/identity/...`
- Create: `migrations/postgres/001_identity.sql`
- Test: `internal/go/identity/*_test.go`, `internal/go/gateway/*_test.go`

**Interfaces:**
- Consumes: generated auth contracts from Task 2.
- Produces: local register/login endpoints and a signed development access token for the headless client.

- [ ] Implement `POST /api/v1/auth/register` and `POST /api/v1/auth/login` with validation and non-leaking error responses.
- [ ] Store password hashes and identity records in PostgreSQL through an identity-owned repository.
- [ ] Add JWT claims containing `sub`, role, issuer, audience, issued-at, and expiry.
- [ ] Add gateway authentication middleware and request correlation ID propagation.
- [ ] Test duplicate registration, invalid credentials, expired token, and authenticated request context.
- [ ] Run Go unit tests; expected: PASS without requiring Kafka or Redis.

### Task 4: Rust runtime and co-op dungeon mode

**Files:**
- Create: `crates/game-runtime/src/lib.rs`
- Create: `crates/dungeon-mode/src/lib.rs`
- Create: `crates/dungeon-mode/tests/validation.rs`
- Test: `crates/game-runtime`, `crates/dungeon-mode`

**Interfaces:**
- Consumes: `GameCommand` and session identifiers from Task 2.
- Produces: a `GameMode` trait with deterministic state transitions, snapshots, and terminal `DungeonResult` values.

- [ ] Define the trait methods for initialization, command application, tick advancement, snapshot generation, and terminal result extraction.
- [ ] Implement a deterministic dungeon mode for two-to-four players with movement, enemy encounter, damage validation, completion, and failure.
- [ ] Reject commands from non-members, invalid sequence numbers, impossible movement deltas, negative/oversized damage, and commands after termination.
- [ ] Add deterministic tests that assert the same command sequence produces the same snapshot and result.
- [ ] Run `cargo test -p game-runtime -p dungeon-mode`; expected: PASS.

### Task 5: Rust session service over WebSocket

**Files:**
- Modify: `services/rust/session/src/main.rs`
- Create: `services/rust/session/src/room.rs`, `src/connection.rs`, `src/protocol.rs`, `src/health.rs`
- Test: `services/rust/session/tests/room_lifecycle.rs`, `tests/reconnect.rs`

**Interfaces:**
- Consumes: `GameMode` from Task 4 and session contracts from Task 2.
- Produces: WebSocket join, command, snapshot, ping/pong, reconnect, and room-close behavior.

- [ ] Implement room lifecycle `creating -> waiting -> running -> finished -> closed` with a hard capacity of four players.
- [ ] Implement one authoritative tick loop; all state mutation occurs on that loop.
- [ ] Implement snapshot delivery and bounded outbound queues so a slow client cannot block the room.
- [ ] Implement reconnect tokens/session identity and latest-snapshot recovery.
- [ ] Add readiness/health endpoints and explicit dependency failure behavior.
- [ ] Test capacity, duplicate join, invalid command, reconnect, terminal result exactly once, and slow-client isolation.
- [ ] Run Rust unit/integration tests; expected: PASS without Kafka by using an event sink fake.

### Task 6: Rust matchmaking service with Redis

**Files:**
- Modify: `services/rust/matchmaking/src/main.rs`
- Create: `services/rust/matchmaking/src/queue.rs`, `src/redis_store.rs`, `src/health.rs`
- Test: `services/rust/matchmaking/tests/queue.rs`

**Interfaces:**
- Consumes: authenticated player identity and matchmaking contracts from Task 2.
- Produces: match tickets, two-to-four-player assignments, room IDs, and session endpoint metadata.

- [ ] Implement enqueue, cancel, status, and assignment operations.
- [ ] Make enqueue idempotent by player ID and request ID.
- [ ] Ensure a player is assigned to at most one active ticket and a room never exceeds four players.
- [ ] Store ephemeral queue/ticket state with explicit TTLs in Redis.
- [ ] Add a fake Redis store for unit tests and a Docker-backed integration test profile.
- [ ] Run matchmaking tests; expected: PASS, including duplicate and concurrent enqueue cases.

### Task 7: Kafka result publication and Go durable result processing

**Files:**
- Create: `internal/go/events/...`, `internal/go/progression/...`, `internal/go/economy/...`
- Create: `cmd/go-progression/main.go`, `cmd/go-economy/main.go`
- Create: `migrations/postgres/002_progression_economy.sql`
- Modify: Rust session event publisher files from Task 5
- Test: Go consumer/idempotency tests and Rust publisher contract tests

**Interfaces:**
- Consumes: `DungeonCompleted`/`DungeonFailed` events from Task 2 and terminal results from Task 5.
- Produces: durable result records, idempotent XP/reward application, and player progression queries.

- [ ] Add Kafka producer/consumer adapters behind interfaces so unit tests do not require Kafka.
- [ ] Publish one versioned terminal event with a stable event ID after a valid session terminates.
- [ ] Persist processed event IDs and apply XP/rewards in one PostgreSQL transaction.
- [ ] Add retry and dead-letter behavior for malformed or permanently failing events.
- [ ] Test duplicate delivery, consumer restart semantics, failed transaction rollback, and malformed payload handling.
- [ ] Run Go tests and a Kafka integration test; expected: PASS.

### Task 8: Headless client, end-to-end flow, and load test

**Files:**
- Modify: `services/rust/headless-client/src/main.rs`
- Create: `services/rust/headless-client/src/scenarios/co_op_dungeon.rs`
- Create: `tests/e2e/co_op_dungeon_test.go` or an equivalent black-box harness
- Create: `scripts/start-dev.sh`, `scripts/stop-dev.sh`, `scripts/test-e2e.sh`
- Modify: `README.md`, `Makefile`, `deployments/docker-compose.yml`

**Interfaces:**
- Consumes: public gateway APIs, matchmaking protocol, session WebSocket protocol, and result event behavior from Tasks 3–7.
- Produces: a documented one-command flow and a repeatable two-to-four-player scenario.

- [ ] Implement register/login, matchmaking, room join, movement/combat commands, snapshot checks, reconnect, and final result verification.
- [ ] Run a two-player happy path and a four-player capacity path.
- [ ] Add a failure path proving an invalid command cannot alter authoritative state.
- [ ] Add a small concurrency/load scenario with explicit success and latency thresholds documented in the README.
- [ ] Run the complete Docker-backed end-to-end command; expected: infrastructure becomes ready, the scenario passes, and cleanup is deterministic.

### Task 9: Open-source readiness and final verification

**Files:**
- Create: `.github/workflows/ci.yml`, `.github/ISSUE_TEMPLATE/bug_report.yml`, `.github/ISSUE_TEMPLATE/feature_request.yml`
- Modify: `README.md`, `CONTRIBUTING.md`, `SECURITY.md`
- Test: CI workflow validation and full local verification

**Interfaces:**
- Consumes: all services, contracts, scripts, and tests from Tasks 1–8.
- Produces: contributor-facing documentation and automated quality gates.

- [ ] Document architecture, local prerequisites, service ports, protocol flow, event semantics, and how to add a new `GameMode`.
- [ ] Add CI jobs for Go tests, Rust tests, formatting, linting, protobuf generation check, and the lightweight integration suite.
- [ ] Verify no secrets, local logs, generated temporary files, or `.DS_Store` artifacts are tracked.
- [ ] Run the full verification command; expected: all checks pass or any environment-dependent check is explicitly labeled.

## Execution order

Implement tasks in order. Tasks 1–2 establish repository and contract boundaries;
Tasks 3–7 build the vertical slice; Task 8 proves the user-visible workflow;
Task 9 makes the result suitable for public contribution.

## Plan self-review

- The approved spec's goals map to Tasks 1–9.
- The plan intentionally postpones graphical clients, persistent worlds,
  QUIC, and Cassandra/Scylla as specified non-goals.
- The highest-risk review inputs are covered in Tasks 4–8.
- The Go/Rust interfaces are contract-first and do not require shared database
  access.
- The folder currently has no Git metadata; repository initialization and the
  first commit are environmental handoff decisions, not hidden implementation
  steps.

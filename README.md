<div align="center">

# SessionForge Game Backend

**An open-source, engine-neutral authoritative multiplayer game backend framework built with Go and Rust.**

[![CI](https://github.com/quang-pham-dev/sessionforge-game-backend/actions/workflows/ci.yml/badge.svg)](https://github.com/quang-pham-dev/sessionforge-game-backend/actions/workflows/ci.yml)
[![Release](https://github.com/quang-pham-dev/sessionforge-game-backend/actions/workflows/release.yml/badge.svg)](https://github.com/quang-pham-dev/sessionforge-game-backend/actions/workflows/release.yml)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](go.mod)
[![Rust](https://img.shields.io/badge/Rust-stable-000000?logo=rust&logoColor=white)](rust-toolchain.toml)

[Quick Start](#quick-start) · [Architecture](#architecture) · [Runtime Map](#runtime-map) · [Add a GameMode](#extending-with-a-new-gamemode) · [Documentation](#documentation) · [Contributing](CONTRIBUTING.md)

</div>

---

## Overview

**SessionForge** provides a modular, contract-first reference architecture and extensible foundation for room-based authoritative multiplayer games. Rather than mixing durable platform APIs and latency-sensitive simulation into one monolith, workloads are split along strict ownership boundaries:

- **Go Platform Plane** — HTTP gateway, identity & token revocation, player progression, economy/inventory, and transactional Kafka result consumers backed by PostgreSQL.
- **Rust Realtime Plane** — Redis-backed matchmaking, authoritative room tick loops, WebSocket transport, reconnect snapshot recovery, and deterministic `GameMode` execution.

The included vertical slice is a **2-to-4 player co-op dungeon** that runs deterministically offline in seconds or end-to-end across Docker Compose with PostgreSQL, Redis, and Kafka.

## Key Features

- **Server-authoritative simulation:** Clients submit intent (`move`, `attack`), never authoritative positions, damage, rewards, or match outcomes.
- **Deterministic `GameMode` runtime:** Versioned [`ModeRegistry`](crates/game-runtime/src/registry.rs), seeded simulation, and `ReplayLog::state_hash()` verification decoupled from WebSocket, Kafka, Redis, and PostgreSQL.
- **Engine-neutral & transport-independent:** Clean REST + gRPC + WebSocket contracts defined in versioned Protobuf under [`contracts/proto/`](contracts/proto/), ready for Unity, Godot, Unreal, web, or headless clients.
- **Exactly-once durable rewards:** Terminal room results emit versioned Kafka events with stable event IDs; Go consumers deduplicate via `processed_game_events` in the same PostgreSQL transaction as XP and currency updates, with retry and dead-letter topics.
- **Resilient realtime connections:** Bounded per-connection outbound queues isolate slow clients from room tick loops, with frame-size limits, rate limits, and token-authenticated reconnect snapshot recovery.
- **Production-minded operations:** Structured JSON logs, provider-neutral `/metrics`, `/health/live`, `/health/ready`, graceful shutdown draining, CI security scanning (`govulncheck`, Trivy, Gitleaks, `cargo-deny`), and GHCR release images with BuildKit provenance and SBOM attestations.

## Why Go + Rust?

| Plane | Language | Responsibilities | Storage / Transport |
| --- | --- | --- | --- |
| **Platform & Business** | Go `1.26+` | Public REST gateway, JWT auth & revocation, progression, economy, durable Kafka consumers | PostgreSQL, Kafka, gRPC, HTTP |
| **Realtime & Simulation** | Rust `stable` | Matchmaking queues, room lifecycle, deterministic tick loop, WebSocket connections, `GameMode` crates | In-memory rooms, Redis, WebSocket, gRPC, Kafka |

Read [ADR 0001](docs/adr/0001-go-rust-workload-boundary.md) and [Service Boundaries](docs/architecture/service-boundaries.md) for the full rationale and ownership invariants.

## Architecture

```mermaid
flowchart TB
    Client["Game Client / Headless Client"]

    subgraph Platform["Go Platform Plane"]
        Gateway["Go Gateway<br/>HTTP :8080"]
        Identity["Go Identity<br/>gRPC :7001 / HTTP :8081"]
        Progression["Go Progression<br/>HTTP :8084"]
        Economy["Go Economy<br/>HTTP :8085"]
    end

    subgraph Realtime["Rust Realtime Plane"]
        Matchmaking["Rust Matchmaking<br/>gRPC :7002 / HTTP :8082"]
        Session["Rust Session<br/>WS :9000 / gRPC :7003 / HTTP :8083"]
        Runtime["GameMode Runtime<br/>dungeon-mode / example-mode"]
    end

    subgraph Infra["Infrastructure"]
        Postgres[("PostgreSQL :5432<br/>Durable Business State")]
        Redis[("Redis :6379<br/>Ephemeral Queues & TTLs")]
        Kafka[("Kafka :9092<br/>Versioned Terminal Events")]
    end

    Client -- "REST /api/v1" --> Gateway
    Client -- "WebSocket Frames" --> Session

    Gateway -- "gRPC" --> Identity
    Gateway -- "gRPC" --> Matchmaking
    Gateway -- "gRPC" --> Session

    Identity --> Postgres
    Matchmaking --> Redis
    Session --> Runtime
    Session -- "Terminal Result" --> Kafka
    Kafka -- "Idempotent Consume" --> Progression
    Kafka -- "Idempotent Consume" --> Economy
    Progression --> Postgres
    Economy --> Postgres
```

**End-to-end flow:** `register/login` → `enqueue ticket` → `assign room (2–4 players)` → `WebSocket auth & join` → `authoritative commands & snapshots` → `reconnect recovery` → `terminal Kafka event` → `transactional XP & rewards`.

## Quick Start

### Prerequisites

- **Go `1.26+`** ([`go.mod`](go.mod))
- **Rust `stable`** with `rustfmt` and `clippy` ([`rust-toolchain.toml`](rust-toolchain.toml))
- **Docker & Docker Compose** (required only for the full Compose stack and infrastructure integration tests)
- **Buf `1.50.0`** (optional — required only when modifying `.proto` contracts)

### Option A: Deterministic Headless Flow (No Docker Required)

Run the offline headless co-op dungeon scenario in seconds without PostgreSQL, Redis, or Kafka:

```bash
make test-e2e
```

This verifies a two-player register-to-room-to-result flow, reconnect snapshot recovery, a four-player room cap, rejection without state mutation for invalid commands, and 100 room transitions completing in under one second locally.

Run all Go and Rust unit tests:

```bash
make test
```

### Option B: Full Docker-Backed Vertical Slice

Start PostgreSQL, Redis, Kafka, and all six Go/Rust services locally:

```bash
cp .env.example .env
./scripts/start-dev.sh
```

Verify readiness and run the opt-in real-process integration suites:

```bash
make readiness
make test-e2e-docker
```

Or run individual integration profiles against the running stack:

```bash
SESSIONFORGE_READINESS_INTEGRATION=1 go test ./tests/integration -run TestServiceReadinessEndpoints -count=1 -v
SESSIONFORGE_COOP_DUNGEON_INTEGRATION=1 go test ./tests/integration -run TestDockerCoOpDungeonFlow -count=1 -v
```

Stop and clean up the local stack:

```bash
./scripts/stop-dev.sh
```

> See [`docs/development/setup.md`](docs/development/setup.md) and [`docs/development/testing.md`](docs/development/testing.md) for the complete command reference, integration flags, and contract tooling.

## Runtime Map

| Component | Language / Image | Responsibility | Host Port | Internal Ports |
| --- | --- | --- | --- | --- |
| **Gateway** (`go-gateway`) | Go | Public REST edge, auth middleware, rate limiting, request correlation | `8080` | `8080` (HTTP) |
| **Identity** (`go-identity`) | Go | Account registration, login, HS256 JWT validation & revocation | `8081` | `7001` (gRPC), `8081` (HTTP) |
| **Progression** (`go-progression`) | Go | Idempotent Kafka consumer for durable player XP & match history | — | `8084` (HTTP health/metrics) |
| **Economy** (`go-economy`) | Go | Idempotent Kafka consumer for durable rewards & currency balances | — | `8085` (HTTP health/metrics) |
| **Matchmaking** (`matchmaking`) | Rust | Idempotent ticket queue, Redis TTL state, 2–4 player room assignment | — | `7002` (gRPC), `8082` (HTTP) |
| **Session** (`session`) | Rust | Authoritative room loop, WebSocket server, reconnect, Kafka terminal publisher | `9000` (WS) | `7003` (gRPC), `8083` (HTTP) |
| **PostgreSQL** | `postgres:16-alpine` | Identity, revocations, progression, economy, `processed_game_events` | `5432` | `5432` |
| **Redis** | `redis:7-alpine` | Ephemeral matchmaking queues and coordination TTLs | `6379` | `6379` |
| **Kafka** | `apache/kafka:4.4.0` | Versioned terminal events, retry, and dead-letter topics | `9092` | `29092` |

## Repository Layout

```text
sessionforge-game-backend/
├── cmd/                        # Go service entrypoints (gateway, identity, progression, economy)
├── internal/go/                # Go domain packages (gateway, identity, progression, economy, events, clients, observability)
├── services/rust/              # Rust binaries (matchmaking, session, headless-client)
├── crates/                     # Reusable Rust crates (game-runtime, dungeon-mode, example-mode, contracts)
├── contracts/                  # Versioned Protobuf definitions, Buf config, and contract verification
├── migrations/postgres/        # Forward-only SQL migrations embedded for startup application
├── deployments/                # Local Docker Compose, Dockerfiles, and provider-neutral production reference
├── tests/                      # Real-dependency integration tests and Docker room load tests
├── benchmarks/                 # In-process Rust session and matchmaking latency benchmarks
├── scripts/                    # Dev lifecycle, E2E runner, contract generation, and release verification scripts
└── docs/                       # PRD, architecture, ADRs, API specs, development guides, operations, and runbooks
```

## Extending with a New `GameMode`

Game rules live in isolated Rust crates implementing `GameMode` and `RegisteredMode` from [`crates/game-runtime`](crates/game-runtime/) — completely independent of WebSocket, Kafka, Redis, or PostgreSQL:

1. Define your mode's commands, configuration, and authoritative state.
2. Implement `GameMode` (deterministic initialization, command validation, tick advancement, bounded snapshots, and explicit terminal results).
3. Register the mode and explicit version in `ModeRegistry` (see [`crates/dungeon-mode`](crates/dungeon-mode/) and [`crates/example-mode`](crates/example-mode/) as references).
4. Add validation, determinism, and `ReplayLog::state_hash()` tests before wiring any new frames into `services/rust/session`.

Follow the step-by-step guide in [`docs/development/game-mode-guide.md`](docs/development/game-mode-guide.md).

## Performance Baseline

Local in-process authoritative benchmark results (run via `make bench-session` and `make bench-matchmaking` on Apple ARM64 `MacBookPro17,1`, 8 cores, 16 GiB RAM):

| Workload | Configuration | p50 | p95 | p99 | Samples |
| --- | --- | ---: | ---: | ---: | ---: |
| Command → Snapshot | 32 rooms, 5,000 cmds/room, 50 ms tick | 25.8 µs | 67.9 µs | 165.0 µs | 160,000 |
| Room Tick | 32 rooms, 50 ms tick interval | 0.25 µs | 5.75 µs | 7.17 µs | 3,200 |
| Reconnect Recovery | 32 rooms repeated reconnect | 16.2 µs | 29.8 µs | 71.4 µs | 3,200 |
| Matchmaking Enqueue | 32 rooms, 4 players/room | 4.92 µs | 7.08 µs | 11.2 µs | 128 |
| Room Assignment | 32 rooms, 4 players/room | 1.75 µs | 2.00 µs | 2.00 µs | 32 |

> **Scope note:** These numbers measure the in-process Rust loops only and do **not** represent networked WebSocket, gateway, Redis, Kafka, or PostgreSQL throughput. See [`docs/operations/performance-baseline.md`](docs/operations/performance-baseline.md) for reproduction commands, Docker load tests, and methodology.

## Documentation

Start at the **[Documentation Hub (`docs/README.md`)](docs/README.md)** or jump directly to:

| Area | Contents |
| --- | --- |
| **[Product Requirements (`docs/prd.md`)](docs/prd.md)** | Vision, principles, target users, MVP scope, and milestone roadmap |
| **[Architecture (`docs/architecture/`)](docs/architecture/README.md)** | System overview, service boundaries, data ownership, runtime flows, realtime & event models |
| **[ADRs (`docs/adr/`)](docs/adr/README.md)** | Accepted architectural decisions, trade-offs, and rejected alternatives (`0001`–`0005`) |
| **[API & Protocols (`docs/api/`)](docs/api/README.md)** | Public REST, internal gRPC, WebSocket frames, Kafka event schemas, compatibility rules |
| **[Development (`docs/development/`)](docs/development/README.md)** | Local setup, testing matrix, `GameMode` guide, contract changes, debugging |
| **[Operations (`docs/operations/`)](docs/operations/README.md)** | Health/readiness, observability, performance baselines, deployment, security, disaster recovery |
| **[Runbooks (`docs/runbooks/`)](docs/runbooks/README.md)** | Local dev, authentication, DB migrations, dependency failures, Kafka recovery, session restarts |
| **[Agent Instructions (`AGENTS.md`)](AGENTS.md)** | Operating contract and invariants for coding agents ([`CLAUDE.md`](CLAUDE.md) for Claude Code) |

## Release and Operations

Push a semantic-version tag (e.g., `v0.1.0`) to trigger the [Release workflow](.github/workflows/release.yml), which verifies Go/Rust tests, scans container images with Trivy, publishes immutable images for all six services to GHCR (`ghcr.io/<owner>/sessionforge-<service>`) with BuildKit provenance and SBOM attestations, and generates GitHub release notes.

- Provider-neutral production reference: [`deployments/production/README.md`](deployments/production/README.md)
- Disaster recovery & rollback procedures: [`docs/operations/disaster-recovery.md`](docs/operations/disaster-recovery.md)
- Release history: [`CHANGELOG.md`](CHANGELOG.md)

## Roadmap

- **Milestone 0 — Documentation & Foundation:** Complete (PRD, architecture, ADRs `0001`–`0005`, contracts, CI).
- **Milestone 1 — Co-op Dungeon Vertical Slice:** Complete (Go platform services, Rust matchmaking/session, deterministic `dungeon-mode`, headless & Docker E2E, idempotent Kafka rewards).
- **Milestone 2 — Contributor-Ready Framework:** Complete (versioned `ModeRegistry`, `example-mode`, replay hashing, performance baselines, security scanning, GHCR release automation).
- **Milestone 3 — Multi-Node & Ecosystem (Planned):** Refresh-token & signing-key rotation, cross-node session placement & durable snapshots, QUIC transport adapter, and client SDK examples.

## Contributing & Security

- Read [`CONTRIBUTING.md`](CONTRIBUTING.md) before opening a pull request.
- Follow our [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) in all community spaces.
- Report security vulnerabilities privately via [`SECURITY.md`](SECURITY.md) — **do not open public issues for security bugs**.

## License

Licensed under the **Apache License, Version 2.0**. See [`LICENSE`](LICENSE) for details.

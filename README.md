# SessionForge Game Backend

An open-source authoritative multiplayer game backend framework built with Go
and Rust.

The first vertical slice is a two-to-four-player room-based co-op dungeon.
Go owns platform and durable business services; Rust owns matchmaking and
authoritative realtime sessions.

## Documentation first

Start with [`docs/prd.md`](docs/prd.md), then read:

1. [`docs/architecture/`](docs/architecture/README.md)
2. [`docs/adr/`](docs/adr/README.md)
3. [`docs/api/`](docs/api/README.md)
4. [`docs/development/`](docs/development/README.md)
5. [`AGENTS.md`](AGENTS.md) or [`CLAUDE.md`](CLAUDE.md) when using a coding agent

## Repository status

The repository is being built incrementally from the approved MVP plan. The
first implementation milestone establishes the monorepo, contracts, local
infrastructure, services, and headless end-to-end flow.

## Local vertical slice

Run the deterministic headless scenario with:

```bash
make test-e2e
```

The scenario proves a two-player register-to-room-to-result flow, reconnect
snapshot recovery, a four-player assignment cap, and rejection without state
mutation for an invalid movement command. The small load check runs 100 room
transitions and must complete in under one second on the development machine.

For the Docker-backed vertical slice, use `./scripts/start-dev.sh` and clean
up with `./scripts/stop-dev.sh`. The real-process integration profiles are
opt-in:

```bash
SESSIONFORGE_READINESS_INTEGRATION=1 go test ./tests/integration -run TestServiceReadinessEndpoints -count=1 -v
SESSIONFORGE_COOP_DUNGEON_INTEGRATION=1 go test ./tests/integration -run TestDockerCoOpDungeonFlow -count=1 -v
make test-e2e-docker
```

The deterministic headless test does not require Kafka, Redis, or PostgreSQL;
the Docker-backed tests do.

## Runtime map

| Component | Responsibility | Local port |
| --- | --- | --- |
| Go gateway | Authenticated HTTP edge and request correlation | `8080` |
| Go identity | Local identity development process | `8081` |
| Rust matchmaking | Ticket queue and room assignment | internal |
| Rust session | Authoritative room runtime/WebSocket boundary | `9000` |
| PostgreSQL | Identity, progression, economy, processed events | `5432` |
| Redis | Ephemeral matchmaking state | `6379` |
| Kafka | Versioned terminal events | `9092` |

The protocol flow is `register/login -> enqueue -> assign room -> join ->
authoritative commands -> snapshot/reconnect -> terminal event -> durable
progression and reward application`. Contracts are versioned under
[`contracts/proto`](contracts/proto), and terminal events use stable IDs for
consumer deduplication.

To add a new game mode, implement `GameMode` in `crates/game-runtime`, keep
state transitions deterministic, expose a bounded snapshot, define explicit
terminal results, then add validation and replay tests before wiring the mode
into the session service. See [`docs/development/game-mode-guide.md`](docs/development/game-mode-guide.md).

## Release and operations

Create semantic-version tags such as `v0.1.0` to trigger the release workflow.
It publishes versioned Go/Rust images to GHCR with BuildKit provenance and
SBOM metadata. The provider-neutral production reference is in
[`deployments/production/`](deployments/production/README.md); recovery
procedures are in [`docs/operations/disaster-recovery.md`](docs/operations/disaster-recovery.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE).

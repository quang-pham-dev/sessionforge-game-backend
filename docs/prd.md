# Product Requirements Document

**Status:** Implemented (MVP vertical slice); Milestone 3 planned
**License:** Apache-2.0
**Primary audience:** Game backend engineers, game developers, students, and open-source contributors

## 1. Product summary

This project is an open-source, engine-neutral backend framework for
authoritative real-time multiplayer games. It combines Go services for durable
platform and business capabilities with Rust services for latency-sensitive
multiplayer workloads.

The first reference game is a room-based co-op dungeon for two to four players.
It is intentionally a vertical slice: small enough to run locally and learn
from, but realistic enough to demonstrate matchmaking, authoritative simulation,
reconnection, durable progression, event-driven processing, and operational
boundaries.

Working product description:

> An open-source authoritative multiplayer game backend framework built with Go
> and Rust, with a reusable platform layer and an extensible game-session
> runtime.

## 2. Problem statement

Game developers often need to build the same backend foundations repeatedly:
identity, player state, matchmaking, rooms, realtime synchronization, rewards,
inventory, and progression. Existing examples are frequently either small
single-service demos or large platforms that are difficult to understand and
run locally.

This project addresses the gap by providing a technically credible reference
architecture that is modular, testable, engine-neutral, and understandable by
contributors who want to learn Go, Rust, distributed systems, and game backend
design.

## 3. Product principles

- **Server authority:** clients submit intent; the server decides outcomes.
- **Explicit ownership:** each service owns its data and business invariants.
- **Workload-driven languages:** Go and Rust are used where each is strongest,
  not for decoration.
- **Local-first learning:** the core flow must be runnable on a developer laptop.
- **Contracts before coupling:** protobuf and versioned events define boundaries.
- **Small vertical slices:** a working end-to-end path is more valuable than a
  large list of disconnected services.
- **Transparent trade-offs:** rejected alternatives and operational costs are
  documented.
- **Engine neutrality:** the backend is not coupled to Unity, Godot, Unreal, or
  a web rendering stack.

## 4. Target users

### Primary users

1. Backend engineers learning Go/Rust game server architecture.
2. Indie game teams needing a self-hosted starting point for realtime co-op.
3. Contributors studying microservices, Kafka, Redis, WebSocket, and server
   authoritative simulation.

### Secondary users

1. Game-engine developers who need a documented protocol and headless reference
   client.
2. Educators and technical writers looking for a complete, inspectable example.
3. Performance-minded developers evaluating Go/Rust service boundaries.

## 5. User journeys

### Contributor journey

1. Clone the repository.
2. Read this PRD and the architecture overview.
3. Start PostgreSQL, Redis, and Kafka with the documented local command.
4. Run the headless client scenario.
5. Read the `GameMode` guide and modify a small rule.
6. Run unit, integration, and end-to-end tests.
7. Submit a focused change with an ADR when a boundary changes.

### Game developer journey

1. Understand the public authentication and matchmaking flow.
2. Connect a client using the documented WebSocket protocol.
3. Implement a new Rust `GameMode` adapter.
4. Reuse identity, player, economy, inventory, and result-processing services.
5. Add game-specific contracts without changing shared platform invariants.

### Operator journey

1. Start the local stack or deploy the documented service set.
2. Verify readiness for PostgreSQL, Redis, Kafka, gateway, matchmaking, and sessions.
3. Inspect correlation IDs, room lifecycle metrics, Kafka consumer lag, and failed results.
4. Follow a runbook when a dependency or service fails.

## 6. MVP requirements

### 6.1 Authoritative co-op dungeon

- A room supports two to four players.
- A room follows `creating`, `waiting`, `running`, `finished`, and `closed` states.
- Clients send commands, not authoritative state.
- The Rust session service validates movement and combat commands.
- The game mode produces deterministic state transitions for the same command sequence.
- The server emits snapshots and gameplay events over WebSocket.
- A disconnected player can reconnect and receive the latest valid snapshot.
- A terminal dungeon result is emitted exactly once.

### 6.2 Platform services

- Go gateway exposes the public REST surface.
- Go identity service supports a local register/login flow.
- Go player/progression service stores player profile, XP, and dungeon results.
- Go economy/inventory service owns durable rewards, currency, and item ownership.
- Rust matchmaking creates idempotent two-to-four-player assignments.

### 6.3 Infrastructure

- PostgreSQL stores durable platform state.
- Redis stores ephemeral queue, presence, room lookup, and coordination state.
- Kafka transports versioned domain events and terminal dungeon results.
- WebSocket is the initial realtime transport.
- Docker Compose provides a reproducible local infrastructure profile.

### 6.4 Developer experience

- A headless client runs the complete happy path.
- Unit tests do not require external infrastructure.
- Integration tests clearly identify infrastructure prerequisites.
- CI checks Go, Rust, protobuf generation, formatting, linting, and a small end-to-end scenario.
- Quick-start documentation is maintained with the implementation.

## 7. Out of scope for MVP

- Persistent shared worlds and MMO-scale sharding.
- QUIC support alongside WebSocket.
- Graphical client or official engine SDK.
- Payments, voice chat, social graphs, UGC, and live-ops dashboards.
- Full anti-cheat, fraud prevention, or competitive ranking guarantees.
- Cassandra, ScyllaDB, or a second distributed database.
- Multi-region deployment and global matchmaking.

## 8. Functional requirements

### Identity and access

- The client can register and authenticate in local development.
- Access tokens carry a player identity and expiry.
- Protected platform calls reject missing, malformed, expired, or invalid tokens.
- Session connections have a verified player identity; a client cannot choose an arbitrary player ID.

### Matchmaking

- A player can enqueue, cancel, and inspect a match ticket.
- Repeating the same request does not create duplicate tickets.
- A match assignment contains a room ID, player membership, and session endpoint.
- Queue state has explicit TTL and cleanup behavior.

### Realtime session

- Only room members can submit commands.
- Commands include request/sequence identifiers for ordering and deduplication.
- Invalid commands produce protocol errors without mutating authoritative state.
- Snapshots have a schema version and monotonic server tick.
- Slow clients are isolated from the room tick loop.
- A finished room rejects further gameplay commands.

### Results and rewards

- The session service emits a versioned result event with a stable event ID.
- Go consumers apply XP/rewards transactionally.
- Re-delivery of an event does not duplicate rewards.
- Failed event processing is observable and recoverable through a documented retry/dead-letter path.

## 9. Non-functional requirements

- Deterministic game-mode tests for command sequences.
- Explicit readiness checks for external dependencies.
- Structured logs with correlation, room, player, and event identifiers where applicable.
- No committed production secrets or generated local logs.
- Clear service ownership and no cross-service table access.
- The first implementation must support a small local vertical slice before optimization work.

Performance targets are intentionally left for the implementation plan after a baseline exists. The project must publish measured numbers with environment details rather than promising universal latency or throughput.

## 10. Success criteria

The MVP is successful when a new contributor can, from a clean checkout:

1. Read the documentation hierarchy and understand the service responsibilities.
2. Start the required infrastructure with one documented command.
3. Run a two-player headless co-op dungeon successfully.
4. Observe an authoritative rejection of an invalid command.
5. Disconnect and reconnect a player without corrupting room state.
6. See a dungeon result reach Go and apply rewards exactly once.
7. Run the relevant unit/integration/end-to-end checks.
8. Add a small `GameMode` rule without modifying identity or economy ownership.

## 11. Project Identity and Naming

**Status:** Finalized (`sessionforge-game-backend`)

The repository was named `sessionforge-game-backend` rather than a generic name such as `game` so its scope and backend/session focus are clear to open-source contributors.

**Product name:** SessionForge
**Repository:** `sessionforge-game-backend`
**Tagline:** *An open-source authoritative multiplayer game backend framework built with Go and Rust.*

Why it fits:

- “SessionForge” remains the product identity and reflects room-based multiplayer without locking the project to dungeons.
- “Game Backend” makes the repository scope explicit: gateway, identity, matchmaking, realtime sessions, and durable game services.
- “Forge” communicates a framework for building multiple games.
- It does not privilege Go or Rust in the public identity.
- It remains valid if persistent worlds or additional transports are added later.

*(Historical alternatives evaluated during initial planning included `game-foundry`, `matchforge`, `realmforge`, `playgrid`, and `arcforge`.)*

## 12. Release strategy

### Milestone 0: Documentation and foundation

Approve the PRD, architecture, ADRs, repository structure, contracts strategy,
and local development expectations.

### Milestone 1: Vertical slice

Ship identity, matchmaking, Rust session, co-op dungeon mode, headless client,
terminal result event, and minimal Go reward processing.

### Milestone 2: Contributor-ready framework

Add a second example game mode, stronger protocol documentation, CI, runbooks,
observability, and extension guides.

### Milestone 3: Production-oriented capabilities

Evaluate scaling, session placement, richer economy/inventory, reconnect across
nodes, alternative transports, and optional distributed storage based on real
use cases.

## 13. Architecture Decision Record Status

Accepted ADRs under [`docs/adr/`](adr/README.md):

- [x] Go/Rust workload boundary ([ADR 0001](adr/0001-go-rust-workload-boundary.md))
- [x] Room-based authoritative sessions ([ADR 0002](adr/0002-authoritative-room-sessions.md))
- [x] WebSocket-first transport abstraction ([ADR 0003](adr/0003-websocket-first-transport.md))
- [x] Kafka event backbone and delivery semantics ([ADR 0004](adr/0004-kafka-event-backbone.md))
- [x] PostgreSQL/Redis/in-memory storage ownership model ([ADR 0005](adr/0005-storage-ownership.md))

Pending ADRs for future milestones:

- [ ] `GameMode` extension and versioning governance model
- [ ] Monorepo and multi-language workspace layout conventions


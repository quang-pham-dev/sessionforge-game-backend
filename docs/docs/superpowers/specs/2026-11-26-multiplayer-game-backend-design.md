# Open Multiplayer Game Backend Framework

**Product requirements:** [`../../prd.md`](../../prd.md)

## Intent

Build an open-source, educationally useful game backend framework for
authoritative, real-time, co-op multiplayer games. The first vertical slice is
a room-based co-op dungeon for two to four players.

The project should demonstrate a practical Go + Rust microservices architecture
without forcing every adopter to copy a large production platform. It must be
possible to run the core stack locally, understand the service boundaries, and
connect to it using a headless client without depending on a specific game
engine.

## Goals

- Provide reusable backend services for multiple games.
- Use Go for platform and business-oriented services.
- Use Rust for latency-sensitive matchmaking and authoritative game sessions.
- Make the Rust game runtime extensible through a `GameMode` adapter interface.
- Provide authoritative room state, command validation, snapshots, reconnect,
  and match results.
- Support two-to-four-player room-based co-op sessions.
- Provide versioned protobuf contracts for gRPC and Kafka events.
- Include a headless client for integration, regression, and load testing.
- Make local development reproducible with documented infrastructure setup.
- Release the project under Apache-2.0.

## Non-goals for the first release

- Persistent shared worlds.
- MMO-scale sharding or cross-region deployment.
- A graphical client or game-engine SDK.
- Anti-cheat beyond server authority and basic command validation.
- Payments, social graphs, voice chat, live operations dashboards, or UGC.
- Supporting WebSocket and QUIC simultaneously.
- Cassandra/ScyllaDB or another distributed game database.
- Making every service independently deployable before the first vertical slice
  works end to end.

## Anti-goals

- Do not put game rules in the API gateway.
- Do not let clients submit authoritative outcomes such as damage dealt,
  rewards, or final positions.
- Do not synchronize every realtime movement through Kafka.
- Do not share one service's database tables with another service.
- Do not introduce microservices only to demonstrate a second language.
- Do not require PostgreSQL, Redis, Kafka, and a graphical client before a
  contributor can run a basic test.

## Chosen approach

The project uses domain-oriented microservices with a workload-based language
boundary.

```text
Game / Headless Client
        | REST/gRPC                         | WebSocket
        v                                   v
Go Gateway + Go platform services     Rust realtime plane
        |                              matchmaking + sessions
        v                                   |
   PostgreSQL                         Redis + memory
        \                                   /
             -------- Kafka events --------
```

Go owns account and durable business state. Rust owns active multiplayer
sessions and their authoritative simulation. The boundary is based on workload,
not on arbitrary service selection.

## Service responsibilities

### Go API Gateway

The gateway exposes the public REST API, authenticates requests, applies
rate-limits, and routes platform operations. It may return the assigned Rust
session endpoint, but it does not proxy realtime traffic, implement game rules,
or own game-session state.

### Go Identity Service

Owns player identity, credential/session issuance, and authentication metadata.
The exact authentication providers remain an implementation decision; the first
release must support a local development flow suitable for the headless client.

### Go Player/Progression Service

Owns player profile, XP, progression, and durable dungeon results. It consumes
validated result events rather than trusting client-submitted rewards.

### Go Economy/Inventory Service

Owns currencies, inventory, item ownership, and reward application. Mutations
must be transactional and idempotent when triggered by Kafka events.

### Rust Matchmaking Service

Owns matchmaking queues and creates session assignments. It uses Redis for
ephemeral queue/presence data and calls the Rust session plane to allocate a
room. Matchmaking decisions must be observable and testable without a live
game client.

### Rust Realtime Game Session Service

Owns room lifecycle, WebSocket connections, authoritative state, tick/update
processing, command validation, snapshots, reconnect, and session shutdown.
Active state is held in memory. Durable outcomes are emitted only after the
session reaches a valid terminal state.

### Rust `GameMode` adapter

The runtime exposes a stable internal interface for game-specific logic. The
first adapter is a co-op dungeon mode with players, enemies, movement, combat,
room completion, and failure conditions. The adapter must not access platform
databases directly; it returns validated domain results to the session runtime.

### Headless client

The client performs login, matchmaking, room join, command submission, snapshot
processing, reconnect, and result verification. It is both executable
documentation and the foundation for integration/load tests.

## Runtime flow

```text
1. Client authenticates through the Go gateway.
2. Client joins the Rust matchmaking queue.
3. Matchmaking creates a two-to-four-player assignment.
4. Clients connect to the assigned room over WebSocket.
5. Rust validates commands and advances the authoritative tick loop.
6. Rust broadcasts snapshots/events to connected clients.
7. A reconnecting client receives the latest valid snapshot.
8. Rust finalizes the dungeon result exactly once.
9. Rust publishes a versioned result event to Kafka.
10. Go progression/economy/inventory consumers apply rewards idempotently.
```

Kafka is for durable domain events, result processing, analytics, and audit.
Movement, combat commands, and snapshots remain on the direct realtime path.

## Contracts and data ownership

- Protobuf is the source of truth for gRPC and event payload schemas.
- Contracts are versioned; incompatible changes require a new version.
- PostgreSQL is the durable store for identity, profile, progression, economy,
  inventory, and dungeon results.
- Redis stores ephemeral matchmaking, presence, room lookup, and coordination
  data.
- Rust memory stores active room state only.
- No service reads another service's tables.
- Kafka consumers use event IDs and idempotency records to tolerate redelivery.

The initial event catalog should include authentication/player lifecycle events,
`dungeon.started`, `dungeon.completed`, `dungeon.failed`, and reward/application
events. Exact topic naming, retention, partitioning, and schema registry choice
remain implementation decisions for the plan.

## Transport

WebSocket is the first realtime transport because it is easy to debug, broadly
supported, and suitable for the headless client. The session protocol must be
defined independently of the WebSocket implementation so a future QUIC
transport can be added without changing game rules.

## Local development and operations

The first release should provide a minimal local profile for PostgreSQL, Redis,
and Kafka, plus commands to start the Go and Rust services and run the headless
client. Configuration must be environment-driven with safe example values;
real secrets must never be committed.

The repository should include structured logs, health/readiness checks,
correlation IDs, basic metrics, and clear failure behavior when dependencies
are unavailable. CI must build both languages, validate protobuf generation,
run unit tests, run service integration tests, and execute a small end-to-end
headless-client scenario.

## Open-source posture

- License: Apache-2.0.
- English README and contribution documentation.
- Architecture decision records for major boundary/protocol decisions.
- `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, issue templates, and
  CI checks before the first public release.
- A working quick start is more important than a large feature list.
- The demo game is a reference implementation, not the framework's only
  supported game.

## Remaining implementation decisions

The implementation plan must settle:

1. Exact Go and Rust service/module layout.
2. Protobuf package/versioning and code-generation toolchain.
3. Kafka topic, partition, consumer-group, retry, and dead-letter strategy.
4. Room tick rate, command sequencing, snapshot cadence, and reconnect rules.
5. Authentication flow and token format.
6. PostgreSQL migration ownership and transaction boundaries.
7. Redis key/TTL conventions.
8. Local Docker Compose profile and production deployment examples.
9. Observability stack and minimum performance targets.
10. Rust `GameMode` API and the first dungeon rules.


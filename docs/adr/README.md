# Architecture Decision Records

Architecture Decision Records (ADRs) capture durable technical decisions that are expensive to rediscover. Every ADR records the context, decision, alternatives considered, and operational consequences.

## ADR Index

| ID | Title | Status | Date |
| --- | --- | --- | --- |
| [0001](0001-go-rust-workload-boundary.md) | Use Go for Platform Services and Rust for Realtime Workloads | Accepted | 2026-11-26 |
| [0002](0002-authoritative-room-sessions.md) | Use Room-Based Authoritative Sessions | Accepted | 2026-11-26 |
| [0003](0003-websocket-first-transport.md) | Use WebSocket as the First Realtime Transport | Accepted | 2026-11-26 |
| [0004](0004-kafka-event-backbone.md) | Use Kafka for Durable Domain Events | Accepted | 2026-11-26 |
| [0005](0005-storage-ownership.md) | PostgreSQL, Redis, and In-Memory Session State | Accepted | 2026-11-26 |

## Naming & Format

Create new ADRs as sequential four-digit files:

```text
0006-short-kebab-title.md
```

Each ADR should include:

- **Status:** `Proposed`, `Accepted`, `Rejected`, or `Superseded`
- **Date:** `YYYY-MM-DD`
- **Context:** problem statement and constraints
- **Decision:** binding choice and scope
- **Alternatives considered:** rejected options and trade-offs
- **Consequences:** operational, maintenance, and migration impact

## Governance Rules

- Never rewrite an `Accepted` ADR to hide history; publish a new superseding ADR and link the two.
- Small, localized implementation choices do not require an ADR.
- Service boundary, protocol, data ownership, security, and operational-model changes require an ADR.

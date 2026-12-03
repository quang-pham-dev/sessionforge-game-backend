# Architecture Documentation

This folder explains how SessionForge is structured and how runtime, storage, and failure responsibilities are divided across Go and Rust services. Implementation changes must remain consistent with [`docs/prd.md`](../prd.md) and accepted ADRs under [`docs/adr/`](../adr/README.md).

## Documents

| Document | Focus |
| --- | --- |
| [`system-overview.md`](system-overview.md) | Context, runtime planes, container topology, and consistency boundaries |
| [`service-boundaries.md`](service-boundaries.md) | Language ownership, responsibilities, anti-responsibilities, and dependency rules |
| [`runtime-flows.md`](runtime-flows.md) | End-to-end authentication, matchmaking, room execution, reconnect, and reward flows |
| [`data-ownership.md`](data-ownership.md) | PostgreSQL, Redis, in-memory room state, and Kafka ownership invariants |
| [`realtime-model.md`](realtime-model.md) | Room actor loop, commands, snapshots, backpressure, and reconnect invariants |
| [`event-driven-model.md`](event-driven-model.md) | Kafka event envelope, delivery semantics, idempotency, retries, and dead-lettering |

Architecture changes require a new ADR in [`docs/adr/`](../adr/README.md) whenever they change a service boundary, public/internal contract model, persistence owner, or operational assumption.

# Architecture Documentation

This folder explains how the system is shaped and how runtime responsibilities
are divided. It describes the target architecture; implementation details must
remain consistent with the PRD and accepted ADRs.

## Documents

- `system-overview.md` — context and container-level architecture.
- `service-boundaries.md` — responsibilities, dependencies, and ownership.
- `runtime-flows.md` — authentication, matchmaking, room, reconnect, and result flows.
- `data-ownership.md` — PostgreSQL, Redis, in-memory state, and Kafka ownership.
- `realtime-model.md` — ticks, commands, snapshots, sequencing, and reconnect.
- `event-driven-model.md` — topics, delivery, retries, idempotency, and evolution.

Architecture changes require an ADR when they change a service boundary,
contract, persistence model, or operational requirement.

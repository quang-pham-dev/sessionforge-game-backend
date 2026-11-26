# ADR 0004: Use Kafka for Durable Domain Events

**Status:** Accepted
**Date:** 2026-11-26

## Context

Dungeon results, rewards, analytics, and audit processing need a durable,
replayable event path. Realtime movement and snapshots need a lower-latency
direct path.

## Decision

Use Kafka for versioned domain events and terminal dungeon results. Do not send
per-tick movement or snapshots through Kafka. Consumers must be idempotent and
must expose retry/dead-letter behavior.

## Alternatives considered

- NATS/JetStream: simpler local setup, but Kafka better matches the learning
  goals for durable event streaming and analytics.
- gRPC only: simpler initial topology, but insufficient for durable fan-out and
  replay-oriented consumers.

## Consequences

Local development has a heavier dependency. Documentation and Compose profiles
must make Kafka startup and failure behavior clear.

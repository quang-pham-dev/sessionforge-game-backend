# ADR 0005: PostgreSQL, Redis, and In-Memory Session State

**Status:** Accepted
**Date:** 2026-11-26

## Context

The framework needs durable business state, ephemeral coordination, and fast
active room state without introducing a distributed database prematurely.

## Decision

- PostgreSQL owns identity, player/progression, economy, inventory, and dungeon results.
- Redis owns matchmaking queues, presence, room lookup, and other TTL-bound coordination data.
- Rust keeps active room state in memory and emits durable outcomes through Kafka.
- No service reads another service's tables.

## Consequences

Session recovery across node loss is a later capability. The MVP must document
the durability boundary and fail safely when a room cannot publish its result.

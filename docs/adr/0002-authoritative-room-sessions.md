# ADR 0002: Use Room-Based Authoritative Sessions

**Status:** Accepted
**Date:** 2026-11-26

## Context

The first framework slice must demonstrate realtime multiplayer while remaining
small enough to run and understand locally.

## Decision

Use independent rooms with two to four players. Rust owns the room lifecycle,
active state, tick loop, command validation, snapshots, reconnect, and terminal
result. The first game mode is a co-op dungeon.

## Alternatives considered

- Persistent world: more representative of an MMO, but introduces sharding,
  handoff, long-lived state, and operational complexity before the core loop is proven.
- Turn-based sessions: easier to test, but does not justify the realtime Rust plane.

## Consequences

Room placement, reconnect, and result finalization are first-class concerns.
Persistent worlds remain a future extension rather than an implicit requirement.

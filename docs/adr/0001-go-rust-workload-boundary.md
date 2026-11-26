# ADR 0001: Use Go for Platform Services and Rust for Realtime Workloads

**Status:** Accepted
**Date:** 2026-11-26

## Context

The framework needs both durable business services and latency-sensitive
authoritative multiplayer sessions. The project also exists to demonstrate a
useful Go/Rust architecture rather than adding a second language arbitrarily.

## Decision

Go owns the gateway, identity, player/progression, economy/inventory, and
durable result processing. Rust owns matchmaking, active sessions, the tick
loop, connection handling, and game-mode execution.

The boundary follows workload and state ownership. It is not a requirement that
every domain be implemented twice or that services call each other through a
shared database.

## Alternatives considered

- Go for every service: simpler operations, but no meaningful Rust runtime demonstration.
- Rust for every service: strong runtime consistency, but less useful for the intended Go/Rust learning boundary.
- Arbitrary per-domain language selection: flexible, but difficult to explain and operate.

## Consequences

The project must maintain protobuf contracts and two language toolchains. The
benefit is a clear educational boundary and a natural place to optimize active
multiplayer workloads.

# ADR 0003: Use WebSocket as the First Realtime Transport

**Status:** Accepted
**Date:** 2026-11-26

## Context

The framework must be engine-neutral and easy for contributors to debug. The
realtime protocol should not be permanently coupled to a single transport.

## Decision

Use WebSocket for the MVP. Define commands, snapshots, sequencing, errors, and
reconnect independently from the WebSocket implementation so a future QUIC
adapter can be added without changing game rules.

## Consequences

The initial headless client and integration tests are straightforward. The
session service must keep transport handling separate from the game runtime.

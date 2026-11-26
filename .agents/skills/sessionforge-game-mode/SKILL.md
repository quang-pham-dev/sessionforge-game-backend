---
name: sessionforge-game-mode
description: Use when designing or implementing authoritative game rules, deterministic ticks, commands, snapshots, reconnect, or terminal results for a SessionForge GameMode.
---

# SessionForge GameMode Practices

- Define the smallest command and authoritative state model first.
- Treat the client as an untrusted source of intent.
- Validate membership, command type, sequence, timing, movement bounds, and resource constraints.
- Keep state transitions deterministic for the same initial state and command sequence.
- Return domain events/results to the runtime; never access Kafka, PostgreSQL, Redis, or WebSocket directly.
- Reject commands after room termination.
- Test valid commands, invalid commands, duplicates, out-of-order commands,
  terminal commands, and snapshot determinism.
- Document every game-specific rule that affects protocol or durable rewards.

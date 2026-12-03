# Realtime Model

**Status:** Implemented (MVP v1 room runtime)

The Rust Session service owns active match state using a single-owner actor loop per room (`RoomActor` in `services/rust/session/src/connection.rs`). Network tasks handle WebSocket framing, size limits, rate limits, and authentication, then submit validated intents to the room actor. Network tasks never mutate game state directly.

## Implemented Runtime Mechanics

- **Room lifecycle:** `creating` → `waiting` → `running` → `finished` → `closed`.
- **Player bounds:** Two to four players per co-op dungeon room (`room_full` returned when capacity is reached).
- **Tick & snapshot loop:** Configurable tick interval (50 ms default in benchmarks); deterministic state transitions executed by the registered `GameMode` (`crates/game-runtime`, `crates/dungeon-mode`).
- **Backpressure isolation:** Each connection uses a bounded `OutboundQueue` (default capacity `64`) and bounded `write_timeout` (`5s`) so slow clients cannot stall the room loop or other players.
- **Input safety:** Default `max_frame_size` of `16 KiB` and `max_messages_per_second` of `30`.
- **Reconnect recovery:** Joining issues a `reconnect_token`; reconnecting validates the token and delivers the latest authoritative snapshot without resetting room progress.

See [`docs/api/realtime.md`](../api/realtime.md) for the exact `ClientFrame`, `ServerFrame`, and error-code wire contract.

## Core Invariants

- A command from an unauthenticated connection or non-member is rejected (`unauthenticated` / `not_in_room`).
- A command after room termination is rejected (`room_finished` / `room_closed`).
- Invalid gameplay commands return `invalid_command` without mutating authoritative state.
- Identical `(mode_id, version, seed, ordered_commands)` inputs produce identical snapshots, terminal results, and `ReplayLog::state_hash()`.
- Snapshot serialization never exposes secrets, credentials, or internal persistence fields.

## Planned Extensions

- Multi-entity `GameSnapshot` wire frames including monotonic `server_tick` and full `PlayerState`/`EnemyState` arrays on the WebSocket surface.
- Request-ID echoing and command deduplication cache across transient socket drops.
- Durable periodic snapshots for cross-node session failover and an optional QUIC transport adapter.

# Realtime WebSocket Protocol

**Status:** Implemented (`protocol_version = 1`)
**Owner:** Rust Session Service (`services/rust/session/src/server.rs`)
**Default local endpoint:** `ws://127.0.0.1:9000`

WebSocket is the initial realtime transport ([ADR 0003](../adr/0003-websocket-first-transport.md)). Command validation, room ticks, snapshots, and terminal result generation live in the transport-independent `RoomActor` and `GameMode` runtime so future transports (such as QUIC) can reuse the same simulation semantics.

## Connection Lifecycle

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Rust Session (:9000)
    participant R as RoomActor / GameMode
    participant K as Kafka

    C->>S: WebSocket connect
    C->>S: {"type":"auth","protocol_version":1,"player_id":"...","access_token":"..."}
    S-->>C: {"type":"authenticated","player_id":"..."}
    C->>S: {"type":"join","room_id":"room-1","reconnect_token":null}
    S->>R: join(player_id)
    S-->>C: {"type":"joined","protocol_version":1,"room_id":"room-1","reconnect_token":"...","enemy_health":100}
    C->>S: {"type":"move","sequence":1,"dx":1,"dy":0}
    S->>R: apply(Move)
    S-->>C: {"type":"snapshot","protocol_version":1,"room_id":"room-1","enemy_health":100}
    Note over C,S: Disconnect & Reconnect
    C->>S: auth + {"type":"join","room_id":"room-1","reconnect_token":"<token>"}
    S->>R: reconnect(player_id, token)
    S-->>C: {"type":"joined",...} (latest snapshot state)
    C->>S: {"type":"attack","sequence":2,"enemy_id":1,"damage":100}
    S->>R: apply_with_terminal(Attack)
    S->>K: publish terminal event (event_id = "<room_id>:terminal:v1")
    S-->>C: {"type":"snapshot",...} + {"type":"finished","event_id":"...","result":{...}}
```

## Wire Format (JSON Text Frames)

All frames use a `"type"` discriminator tag (`snake_case`).

### Client → Server (`ClientFrame`)

| `type` | Fields | Description |
| --- | --- | --- |
| `auth` | `protocol_version` (`1`), `player_id`, `access_token` | Authenticates the WebSocket connection; must be sent before `join` |
| `join` | `room_id`, `reconnect_token` (optional string) | Joins a room for the first time (`reconnect_token: null`) or reconnects with a previously issued token |
| `move` | `sequence` (`u64`), `dx` (`i32`), `dy` (`i32`) | Submits movement intent; rejected without state mutation if out of bounds or invalid |
| `attack` | `sequence` (`u64`), `enemy_id` (`u32`), `damage` (`i32`) | Submits combat intent; server enforces authoritative damage, cooldowns, and victory/wipe rules |
| `ping` | *(none)* | Keep-alive probe |
| `close` | *(none)* | Requests graceful connection close |

Example frames:

```json
{"type":"auth","protocol_version":1,"player_id":"p1","access_token":"<jwt>"}
{"type":"join","room_id":"room-1","reconnect_token":null}
{"type":"move","sequence":1,"dx":1,"dy":0}
{"type":"attack","sequence":2,"enemy_id":1,"damage":50}
```

### Server → Client (`ServerFrame`)

| `type` | Fields | Description |
| --- | --- | --- |
| `authenticated` | `player_id` | Confirms connection authentication |
| `joined` | `protocol_version`, `room_id`, `reconnect_token`, `enemy_health` | Confirms room join or reconnect and delivers initial/latest snapshot state |
| `snapshot` | `protocol_version`, `room_id`, `enemy_health` | Authoritative state update after an accepted command |
| `finished` | `event_id`, `result` (`completed` with `reward_points`, or `failed` with `reason`) | Emitted when the room reaches a terminal state |
| `pong` | *(none)* | Reply to `ping` |
| `error` | `code` | Stable machine-readable error code; authoritative state is not mutated |
| `closed` | *(none)* | Confirms graceful close |

## Protocol Error Codes

| `code` | Trigger | Connection Action |
| --- | --- | --- |
| `frame_too_large` | Frame exceeds `max_frame_size` (default **16 KiB**) | Error sent, connection closed |
| `rate_limited` | Client exceeds `max_messages_per_second` (default **30 msg/s**) | Error sent, connection closed |
| `invalid_frame` | Malformed JSON or unknown frame `type` | Error sent, connection stays open |
| `unsupported_protocol` | `protocol_version != 1` or empty `player_id`/`access_token` | Error sent, connection stays open |
| `unauthorized` | Authenticator rejects `player_id` / `access_token` | Error sent, connection stays open |
| `unauthenticated` | `join`, `move`, or `attack` sent before `auth` | Error sent, connection stays open |
| `not_in_room` | Command sent before `join` or by non-member | Error sent, connection stays open |
| `room_full` | Room has reached maximum player capacity (4 players) | Error sent, connection stays open |
| `duplicate_join` | Player already joined the room | Error sent, connection stays open |
| `invalid_reconnect_token` | Reconnect token missing, mismatched, or invalid | Error sent, connection stays open |
| `room_finished` | Gameplay command sent after terminal completion | Error sent, connection stays open |
| `room_closed` | Room is closed | Error sent, connection stays open |
| `invalid_command` | Rejected by `GameMode` validation (e.g., invalid move delta, cooldown) | Error sent, state unchanged |

## Backpressure & Safety Limits

Default `ServerConfig` values in `services/rust/session/src/server.rs`:

- `max_frame_size`: `16 KiB`
- `outbound_capacity`: `64` queued frames per connection (slow clients hit `QueueFull` without blocking the room actor)
- `max_messages_per_second`: `30`
- `write_timeout`: `5 seconds`

> **Planned extensions:** Richer multi-entity snapshots including `server_tick`, `request_id` echoing, and full `PlayerState`/`EnemyState` arrays (matching `session.proto`'s `GameSnapshot`), plus a binary Protobuf or QUIC transport adapter for higher-frequency game modes.

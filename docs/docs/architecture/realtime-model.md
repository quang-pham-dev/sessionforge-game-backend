# Realtime Model

**Status:** Proposed; exact tick and snapshot values are implementation-plan decisions.

The session runtime has one state-owner loop per room. Network tasks decode and
authenticate messages, then enqueue commands. They do not mutate game state.

## Message categories

- `client_command` — player intent with room ID, player ID, request ID, and sequence.
- `server_snapshot` — authoritative state with schema version and server tick.
- `server_event` — discrete events such as hit, defeat, join, or room completion.
- `protocol_error` — a rejected command with a stable error code.

## Invariants

- A command from a non-member is rejected.
- A command after room termination is rejected.
- Duplicate request IDs are safe to retry.
- Server ticks are monotonic within a room.
- Snapshot serialization never exposes secrets or internal persistence fields.
- A slow client cannot block the room loop or other clients.

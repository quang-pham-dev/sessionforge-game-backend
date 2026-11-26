# Realtime WebSocket Protocol

The first transport is WebSocket. The message envelope remains independent of
the transport so a future QUIC adapter can reuse the same commands and snapshots.

## Envelope

```json
{
  "version": 1,
  "type": "move",
  "request_id": "uuid",
  "client_sequence": 12,
  "payload": {}
}
```

Server messages include `server_tick` and use stable error codes. The server is
authoritative for position, damage, enemy state, completion, and rewards.

## Required behaviors

- Authenticate before joining a room.
- Reject unknown message types and malformed payloads.
- Preserve request IDs in protocol errors and acknowledgements.
- Send a snapshot after successful reconnect.
- Close or quarantine connections that exceed message-size or rate limits.

# Runtime Flows

**Status:** Implemented (MVP vertical slice)

This document traces the primary end-to-end flows across the Go platform plane, Rust realtime plane, and Kafka event backbone.

```mermaid
sequenceDiagram
    participant Client
    participant Gateway as Go Gateway
    participant Identity as Go Identity
    participant Match as Rust Matchmaking
    participant Session as Rust Session
    participant Kafka
    participant Consumers as Go Progression & Economy

    Client->>Gateway: POST /api/v1/auth/register or /login
    Gateway->>Identity: gRPC Register / Login
    Identity-->>Gateway: PlayerIdentity + JWT (HS256)
    Gateway-->>Client: access_token

    Client->>Gateway: POST /api/v1/matchmaking/tickets (Bearer JWT)
    Gateway->>Identity: gRPC ValidateToken
    Gateway->>Match: gRPC Enqueue (player_id, game_mode)
    Match-->>Gateway: MatchTicket (QUEUED / ASSIGNED)
    Gateway-->>Client: ticket_id, room_id, session_endpoint

    Client->>Session: WebSocket connect + auth + join
    Session-->>Client: joined (reconnect_token, initial snapshot)
    Client->>Session: move / attack commands
    Session-->>Client: authoritative snapshot (or protocol error)

    Note over Client,Session: Reconnect uses join + reconnect_token to recover latest snapshot

    Client->>Session: final winning/wiping command
    Session->>Kafka: Publish terminal event (event_id = "<room_id>:terminal:v1")
    Session-->>Client: finished (event_id, result)
    Kafka->>Consumers: Deliver terminal event (at-least-once)
    Consumers->>Consumers: TX: insert processed_game_events + apply XP/rewards
```

## 1. Authentication

1. Client registers or logs in via the Go Gateway (`POST /api/v1/auth/register` or `POST /api/v1/auth/login`).
2. Identity verifies credentials against PostgreSQL and issues a short-lived HS256 JWT carrying subject (`player_id`), role, expiry, and unique `jti`.
3. For every protected REST call, the Gateway validates the token through Identity's `ValidateToken` gRPC method (checking signature, expiry, and revocation status).
4. Logout (`POST /api/v1/auth/logout`) records the token `jti` in PostgreSQL revocations via `RevokeToken`.
5. Downstream services receive the authenticated `player_id` inside `RequestContext`; untrusted client-supplied player IDs are never accepted on protected platform operations.

## 2. Matchmaking and Room Assignment

1. Client submits an idempotent ticket via `POST /api/v1/matchmaking/tickets`.
2. Rust Matchmaking stores the ticket in Redis with an explicit TTL.
3. Once two to four compatible tickets are queued for a mode, Matchmaking assigns them to a room (`room_id` + `session_endpoint`).
4. Clients poll `GET /api/v1/matchmaking/tickets/{ticketID}` (or cancel via `DELETE`) until status transitions to `TICKET_STATUS_ASSIGNED`.

## 3. Authoritative Room Execution & Reconnect

1. Clients connect directly to the assigned Rust Session WebSocket endpoint (`ws://127.0.0.1:9000` locally).
2. The client sends `auth` (`protocol_version: 1`) followed by `join`.
3. The room actor validates membership, enforces the four-player cap, and issues a `reconnect_token` along with initial snapshot state.
4. Network tasks decode and rate-limit frames, then forward commands to the single-owner `RoomActor` running the registered `GameMode`.
5. Invalid commands return a stable `error` code without mutating authoritative state.
6. Disconnected players reconnect by authenticating and sending `join` with their `reconnect_token` to recover the latest valid snapshot.

## 4. Terminal Result and Durable Rewards

1. When `GameMode` reaches a terminal state (`Completed` or `Failed`), the Session publishes one versioned terminal event to `sessionforge.dungeon-results.v1` with stable `event_id` (`<room_id>:terminal:v1`).
2. Go Progression (`sessionforge-progression-v1`) and Go Economy (`sessionforge-economy-v1`) consume the event independently.
3. Each consumer validates the payload, inserts the `event_id` into `processed_game_events`, and applies XP/currency mutations in a single PostgreSQL transaction.
4. Duplicate deliveries or consumer restarts acknowledge safely without duplicating rewards; persistent failures route through `.retry` and `.dlq`.

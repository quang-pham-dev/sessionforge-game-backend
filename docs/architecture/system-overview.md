# System Overview

**Status:** Implemented (MVP vertical slice)

SessionForge separates durable platform operations (Go) from latency-sensitive authoritative gameplay (Rust). Clients authenticate and matchmake through the Go Gateway, then connect directly to the assigned Rust Session endpoint over WebSocket.

```mermaid
flowchart TB
    Client["Game Client / Headless Client"]

    subgraph Platform["Go Platform Plane"]
        Gateway["Go Gateway<br/>HTTP :8080"]
        Identity["Go Identity<br/>gRPC :7001 / HTTP :8081"]
        Progression["Go Progression<br/>HTTP :8084"]
        Economy["Go Economy<br/>HTTP :8085"]
    end

    subgraph Realtime["Rust Realtime Plane"]
        Matchmaking["Rust Matchmaking<br/>gRPC :7002 / HTTP :8082"]
        Session["Rust Session<br/>WS :9000 / gRPC :7003 / HTTP :8083"]
        GameMode["GameMode Crates<br/>dungeon-mode / example-mode"]
    end

    subgraph Data["Data & Event Backbone"]
        Postgres[("PostgreSQL :5432")]
        Redis[("Redis :6379")]
        Kafka[("Kafka :9092")]
    end

    Client -- "REST /api/v1" --> Gateway
    Client -- "WebSocket" --> Session

    Gateway -- "gRPC" --> Identity
    Gateway -- "gRPC" --> Matchmaking
    Gateway -- "gRPC" --> Session

    Identity --> Postgres
    Matchmaking --> Redis
    Session --> GameMode
    Session -- "Terminal Results" --> Kafka
    Kafka --> Progression
    Kafka --> Economy
    Progression --> Postgres
    Economy --> Postgres
```

The Gateway deliberately does **not** proxy per-tick realtime traffic. Keeping active room loops off the HTTP edge preserves low jitter and allows session capacity to scale independently of platform APIs.

## Runtime Planes

- **Control / Platform Plane (Go):** public REST edge, rate limiting, JWT issuance/revocation, durable player profiles, XP progression, economy/rewards, and idempotent event consumption.
- **Realtime Plane (Rust):** idempotent matchmaking queues, room allocation, in-memory authoritative state, tick loops, command validation, snapshots, reconnect recovery, and deterministic `GameMode` execution.
- **Event Plane (Kafka):** durable versioned terminal events (`sessionforge.dungeon-results.v1`, `.retry`, `.dlq`) decoupling room completion from downstream progression, economy, analytics, and audit consumers.

## Consistency Boundary

The Rust Session service is authoritative during an active match. PostgreSQL becomes the durable source of truth for match outcomes only after the session emits a terminal event with a stable `event_id` and Go consumers record `processed_game_events` alongside XP and currency updates in the same database transaction.

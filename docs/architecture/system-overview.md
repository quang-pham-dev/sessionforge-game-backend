# System Overview

**Status:** Accepted for MVP

The system has a Go platform plane and a Rust realtime plane. The public
gateway is the entry point for durable platform operations. Realtime clients
connect to the Rust session endpoint returned by matchmaking.

```text
Client
 ├── REST → Go Gateway → Go platform services → PostgreSQL
 └── WebSocket → Rust Session Service → memory
                         │
                    Redis coordination
                         │
                    Kafka result events
```

The gateway does not proxy every realtime message. This keeps the tick loop out
of the HTTP edge and allows session capacity to scale independently.

## Runtime planes

- **Control/platform plane:** identity, profiles, progression, economy,
  inventory, durable results, authentication, and public REST.
- **Realtime plane:** matchmaking, room allocation, active state, ticks,
  commands, snapshots, reconnect, and terminal result creation.
- **Event plane:** Kafka topics for durable fan-out, reward processing,
  analytics, and audit.

## Consistency boundary

The realtime plane is authoritative during a match. PostgreSQL becomes the
source of truth for the durable result only after the Rust session emits a
terminal event and the Go consumers process it transactionally.

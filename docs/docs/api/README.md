# API and Protocol Documentation

This folder documents contracts between clients, services, and event consumers.
Generated code is not the source of truth; versioned protobuf definitions are.

## Documents

- `rest.md` — public gateway endpoints and authentication behavior.
- `rpc.md` — internal gRPC service contracts.
- `realtime.md` — WebSocket commands, snapshots, errors, and reconnect.
- `events.md` — Kafka topics, schemas, delivery semantics, and idempotency.
- `compatibility.md` — versioning and backward-compatibility rules.

Every contract example must show identifiers, version fields, error behavior,
and ownership of the resulting state change.

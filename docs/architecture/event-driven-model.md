# Event-Driven Model

**Status:** Implemented (`v1` terminal dungeon results)

Kafka carries durable domain events and terminal match outcomes ([ADR 0004](../adr/0004-kafka-event-backbone.md)). Realtime movement, combat ticks, and snapshots never traverse Kafka.

## Event Envelope Requirements

Every domain event uses a versioned Protobuf envelope ([`dungeon_events.proto`](../../contracts/proto/sessionforge/events/v1/dungeon_events.proto)):

- `event_id` — deterministic deduplication identifier (e.g., `<room_id>:terminal:v1`).
- `event_type` & `schema_version` — explicit schema identification.
- `aggregate_id` — room or entity identifier used for ordering/partitioning.
- `producer` — producing service identity.
- `occurred_at` — UTC timestamp.

## Delivery & Idempotency Semantics

- **At-least-once delivery:** Consumers treat every incoming message as potentially duplicated or redelivered.
- **Transactional deduplication:** Go Progression and Economy consumers record `event_id` in `processed_game_events` within the same PostgreSQL transaction as durable XP and currency updates.
- **Bounded retries & DLQ:** Transient consumer failures retry up to `KAFKA_MAX_ATTEMPTS` (default `3`) via the retry topic before routing to the dead-letter topic for operator inspection and replay.

## Topics: Implemented vs. Planned

### Implemented (`v1`)

| Topic | Role | Consumers |
| --- | --- | --- |
| `sessionforge.dungeon-results.v1` | Terminal dungeon completion/failure results | `sessionforge-progression-v1`, `sessionforge-economy-v1` |
| `sessionforge.dungeon-results.v1.retry` | Bounded retry stream | Retry consumer pipeline |
| `sessionforge.dungeon-results.v1.dlq` | Permanently failed / poisoned messages | Operator triage & replay ([runbook](../runbooks/kafka-consumer-recovery.md)) |

### Planned Future Event Families

As additional platform capabilities and analytics consumers are introduced, future event families will follow the same versioned naming and envelope rules:

- `sessionforge.player-lifecycle.v1`
- `sessionforge.dungeon-started.v1`
- `sessionforge.reward-applied.v1`

See [`docs/api/events.md`](../api/events.md) for full Protobuf schema details and consumer configuration defaults.

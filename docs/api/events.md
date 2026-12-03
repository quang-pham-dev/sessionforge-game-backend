# Kafka Events

**Status:** Implemented (`v1` terminal dungeon results)
**Schema source of truth:** [`contracts/proto/sessionforge/events/v1/dungeon_events.proto`](../../contracts/proto/sessionforge/events/v1/dungeon_events.proto)
**Adapter implementation:** `services/rust/session/src/events.rs` (producer), `internal/go/events/` (consumers)

Kafka transports durable domain events and terminal match results. It is **never** used for per-tick movement or realtime snapshot synchronization ([ADR 0004](../adr/0004-kafka-event-backbone.md)).

## Topics and Consumer Groups

Provisioned in local development by the `kafka-init` service in [`deployments/docker-compose.yml`](../../deployments/docker-compose.yml) and configured in [`internal/go/events/consumer_config.go`](../../internal/go/events/consumer_config.go):

| Topic | Purpose | Partitions (Local) |
| --- | --- | ---: |
| `sessionforge.dungeon-results.v1` | Primary terminal dungeon result stream | `1` |
| `sessionforge.dungeon-results.v1.retry` | Transient retry topic for recoverable consumer failures | `1` |
| `sessionforge.dungeon-results.v1.dlq` | Dead-letter topic for permanently invalid or exhausted events | `1` |

| Consumer Group | Service | Durable Side Effect |
| --- | --- | --- |
| `sessionforge-progression-v1` | Go Progression (`cmd/go-progression`) | Applies player XP and match history in PostgreSQL |
| `sessionforge-economy-v1` | Go Economy (`cmd/go-economy`) | Applies player currency/reward balances in PostgreSQL |
| `sessionforge-results-v1` | Integration/shared result processor | Combined verification consumer group |

## Protobuf Schemas (`sessionforge.events.v1`)

### `EventEnvelope`

Every event embeds a versioned envelope:

| Field | Type | Description |
| --- | --- | --- |
| `event_id` | `string` | Stable deterministic deduplication key (e.g., `<room_id>:terminal:v1`) |
| `event_type` | `string` | Logical event name |
| `schema_version` | `uint32` | Event schema version (`1`) |
| `producer` | `string` | Producing service identifier |
| `aggregate_id` | `string` | Room or aggregate identifier (also used for ordering/partitioning) |
| `occurred_at` | `google.protobuf.Timestamp` | Event creation timestamp |

### Terminal Event Payloads

- **`DungeonCompleted`**: `envelope`, `room_id`, `game_mode`, `player_ids`, `rewards` (`PlayerReward`: `player_id`, `experience`, `currencies` map), `duration_ticks`.
- **`DungeonFailed`**: `envelope`, `room_id`, `game_mode`, `player_ids`, `failure_code`, `duration_ticks`.

## Delivery, Idempotency, and Retry Semantics

1. **At-least-once delivery:** Consumers assume events may be redelivered after crashes, rebalances, or operator replays.
2. **Envelope & payload validation:** Consumers reject malformed envelopes or invalid payloads before opening business mutations.
3. **Transactional deduplication:** Consumers insert `event_id` into `processed_game_events` in the **same PostgreSQL transaction** as XP or currency updates (`migrations/postgres/002_progression_economy.sql`). Duplicate deliveries are acknowledged as no-ops.
4. **Commit after durability:** Kafka offsets are committed only after the PostgreSQL transaction commits.
5. **Bounded retries and DLQ:** Default `MaxAttempts` is `3` (configurable via `KAFKA_MAX_ATTEMPTS`, default `RetryBackoff: 100ms`, `ReadTimeout`/`WriteTimeout: 10s`). Exhausted or permanently invalid events route to `sessionforge.dungeon-results.v1.dlq` for operator inspection and replay.

See [`docs/runbooks/kafka-consumer-recovery.md`](../runbooks/kafka-consumer-recovery.md) for lag investigation and safe event replay procedures.

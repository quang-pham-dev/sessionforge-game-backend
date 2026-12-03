# Runbook: Kafka Consumer Recovery

**Status:** Implemented (`sessionforge.dungeon-results.v1`, `.retry`, `.dlq`)

Use this runbook when Progression (`sessionforge-progression-v1`) or Economy (`sessionforge-economy-v1`) experiences consumer lag, retry spikes, or dead-lettered events.

## Prerequisites

- Access to Kafka broker tooling (`kafka-consumer-groups.sh`, `kafka-console-consumer.sh`) and PostgreSQL read access to `processed_game_events`.
- Review event contract details in [`docs/api/events.md`](../api/events.md).

## Diagnosis & Recovery Procedure

1. **Capture incident details:** record topic (`sessionforge.dungeon-results.v1`, `.retry`, or `.dlq`), partition, consumer group, `event_id` (`<room_id>:terminal:v1`), and error log reason.
2. **Inspect consumer lag** (local Docker Compose example):
   ```bash
   docker compose --env-file .env -f deployments/docker-compose.yml exec kafka \
     /opt/kafka/bin/kafka-consumer-groups.sh --bootstrap-server kafka:29092 \
     --describe --group sessionforge-progression-v1
   ```
3. **Check idempotency state in PostgreSQL** before replaying any terminal event:
   - Query `processed_game_events` for the target `event_id`.
   - If the `event_id` is already committed for that consumer, replaying is a safe no-op.
4. **Fix the root cause** (transient DB outage, schema bug, or malformed payload) and deploy/restart the healthy consumer.
5. **Replay safely** from `.dlq` or retained primary topic window once the consumer is healthy.
6. **Verify post-recovery state:** confirm expected XP/currency rows in PostgreSQL, verify consumer lag returns to `0`, and check `/metrics` on `:8084` (Progression) and `:8085` (Economy).

## Failure Signals

- Rising consumer lag or repeated retry attempts (`KAFKA_MAX_ATTEMPTS`, default `3`).
- Messages landing on `sessionforge.dungeon-results.v1.dlq`.
- Non-zero dependency error counters on Progression/Economy `/metrics`.

## Safety Rules

- Never manually credit XP or currency directly in SQL without recording the corresponding `event_id` and operator audit note.
- Always confirm transactional deduplication (`processed_game_events`) is active before resetting consumer offsets.

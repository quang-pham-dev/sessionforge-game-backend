# Disaster recovery

## Recovery priorities

1. Restore PostgreSQL and verify migrations and processed-event records.
2. Restore Kafka topics and consumer offsets or replay from the retained event
   window.
3. Restore Redis as ephemeral matchmaking state; queued tickets may be lost
   and clients must re-enqueue.
4. Start identity, matchmaking, session, progression, economy, then gateway
   and wait for readiness checks.

## Backups and restore

PostgreSQL backups must include identity, progression, economy, revocation, and
`processed_game_events` tables. Test restores regularly in an isolated
environment and verify a known registration, event deduplication record, and
reward query before accepting traffic.

Kafka retention must cover the agreed replay window. If offsets are lost,
replay only after confirming the consumers' idempotency boundary; processed
event IDs make duplicate durable applications safe.

Redis is not the source of truth. Do not restore stale matchmaking keys as if
they were authoritative assignments.

## Rollback and failure handling

Application rollback is an image-version change. Database migrations must be
expand/contract compatible so the previous application can run during rollback.
If a migration is destructive or irreversible, stop the rollout and restore
the database snapshot instead of attempting an application-only rollback.

Record recovery time, data-loss window, restored image versions, migration
versions, Kafka offsets, and unresolved client reconnects in the incident log.

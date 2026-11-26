# Observability

Every service emits structured logs with timestamp, level, service, version,
request ID, and relevant player/room/event IDs. Secrets, tokens, passwords, and
full credential payloads must never be logged.

Minimum metrics:

- Gateway request count and latency by route/status.
- Matchmaking queue depth, assignment latency, and ticket failures.
- Active rooms, players per room, tick duration, command rejection count, and
  outbound queue saturation.
- Kafka consumer lag, retries, dead-letter count, and result processing latency.
- PostgreSQL/Redis dependency errors.

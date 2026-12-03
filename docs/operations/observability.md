# Observability

**Status:** Implemented (provider-neutral logs, metrics, and trace context)

Every service emits structured logs with timestamp, level, service, version, request ID, and relevant player/room/event IDs. Secrets, tokens, passwords, and full credential payloads must never be logged.

Go services use the provider-neutral `internal/go/observability` package.
It emits JSON through the standard library `log/slog` API and defines stable
fields for `service`, `request_id`, `player_id`, `room_id`, `ticket_id`,
`event_id`, and `protocol_version`. A vendor-specific exporter may be added
later without changing domain code.

The Gateway currently exposes `GET /metrics` as a provider-neutral JSON
snapshot with request count, error count, and cumulative request latency. A
Prometheus/OpenTelemetry exporter can be added at the deployment boundary
without changing the HTTP handlers.

The Rust session and matchmaking health listeners expose `GET /metrics` with
runtime counters for command rejection, reconnects, room tick duration,
queue depth, assignment/event lag, and dependency errors. Progression and
economy expose the same health and metrics contract on ports `8084` and
`8085` inside the Compose network.

Inbound HTTP `traceparent` and `X-Protocol-Version` values are preserved in a
provider-neutral trace context. The context is available to service adapters;
domain code does not depend on an OpenTelemetry SDK.

Gateway and identity HTTP servers drain in-flight HTTP requests for up to ten
seconds after `SIGINT` or `SIGTERM`. Identity also gracefully stops its gRPC
server during the same shutdown sequence. Rust session and matchmaking
services stop accepting new work, drain active connections for up to ten
seconds, and expose service-level metrics through their internal health
listeners.

Minimum metrics:

- Gateway request count and latency by route/status.
- Matchmaking queue depth, assignment latency, and ticket failures.
- Active rooms, players per room, tick duration, command rejection count, and
  outbound queue saturation.
- Kafka consumer lag, retries, dead-letter count, and result processing latency.
- PostgreSQL/Redis dependency errors.

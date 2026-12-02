# Health and Readiness

- **Liveness:** the process is running and its event loop can respond.
- **Readiness:** required dependencies and contracts are available for the
  service's declared responsibilities.
- **Degraded:** optional consumers or analytics may be unavailable without
  making the core session path ready; this must be explicit.

Readiness responses must identify a stable dependency code without exposing
credentials or internal secrets.

## HTTP contract

The Go gateway and identity HTTP processes expose:

- `GET /health/live` returns `200` with `{"status":"live"}` when the
  process can serve requests.
- `GET /health/ready` returns `200` with `{"status":"ready"}` when the
  process has completed startup and is accepting traffic.

These endpoints are intentionally unauthenticated and contain no dependency
credentials. The Go readiness endpoints represent successful process startup
after required initialization; dependency failures are surfaced through
service health checks and dependency metrics.

The Rust services also expose the same contract on internal HTTP listeners:

- matchmaking: `MATCHMAKING_HTTP_ADDR`, default `0.0.0.0:8082`; readiness
  performs a Redis ping.
- session: `SESSION_HTTP_ADDR`, default `0.0.0.0:8083`; readiness confirms the
  session process is running. Kafka dependency degradation is surfaced through
  publisher logs and dependency metrics until an asynchronous dependency probe
  is added.
- progression: `PROGRESSION_HTTP_ADDR`, default `0.0.0.0:8084`.
- economy: `ECONOMY_HTTP_ADDR`, default `0.0.0.0:8085`.

Progression and economy start their health listeners only after PostgreSQL
migrations and Kafka initialization succeed. All health listeners support
graceful shutdown through their parent service context. The readiness
integration profile verifies the externally published Go endpoints; Docker
Compose runtime verification covers all internal Rust and Go listeners.

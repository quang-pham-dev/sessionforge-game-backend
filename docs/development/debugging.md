# Debugging Guide

**Status:** Implemented

## Start With Correlation Identifiers

SessionForge propagates structured correlation fields across HTTP, gRPC, WebSocket, and Kafka boundaries ([`docs/operations/observability.md`](../operations/observability.md)):

- `request_id` (`X-Request-ID` response header on Gateway HTTP calls)
- `traceparent` and `X-Protocol-Version`
- `player_id`, `ticket_id`, `room_id`, and `event_id` (`<room_id>:terminal:v1`)

Trace failures end-to-end in order: **Gateway REST → Identity gRPC → Matchmaking Redis/gRPC → Session WebSocket/RoomActor → Kafka topic → Progression/Economy PostgreSQL transaction**.

## Quick Health & Metrics Checks

When the local Compose stack is running (`./scripts/start-dev.sh`):

```bash
# Container health overview
make readiness

# Public Go Gateway & Identity endpoints
curl -sS http://127.0.0.1:8080/health/ready
curl -sS http://127.0.0.1:8080/metrics
curl -sS http://127.0.0.1:8081/health/ready

# Tail logs for a specific service
docker compose --env-file .env -f deployments/docker-compose.yml logs -f gateway session
```

Internal health and metrics endpoints inside the Compose network:
- Matchmaking: `matchmaking:8082` (`/health/ready`, `/metrics`)
- Session: `session:8083` (`/health/ready`, `/metrics`)
- Progression: `progression:8084` (`/health/ready`, `/metrics`)
- Economy: `economy:8085` (`/health/ready`, `/metrics`)

## Common Local Issues

| Symptom | Likely Cause | Next Step |
| --- | --- | --- |
| `401 authentication required` on valid JWT | Identity cannot reach PostgreSQL (fail-closed revocation check) or `SESSIONFORGE_JWT_SECRET` mismatch | Check Identity logs & [`docs/runbooks/authentication.md`](../runbooks/authentication.md) |
| `429 too many authentication attempts` during load test | Gateway auth rate limit defaults to `10/min` per IP | Set `SESSIONFORGE_AUTH_RATE_LIMIT` consistently on Gateway and load test |
| `503 downstream service unavailable` | Matchmaking, Identity, or Session container not ready or timed out (`SERVICE_CALL_TIMEOUT`) | Run `make readiness` and inspect [`docs/runbooks/dependency-failure.md`](../runbooks/dependency-failure.md) |
| Rewards not appearing after dungeon completion | Kafka consumer lag, topic init delay, or message routed to `.dlq` | Inspect Progression/Economy logs and [`docs/runbooks/kafka-consumer-recovery.md`](../runbooks/kafka-consumer-recovery.md) |

Never paste real production secrets, passwords, or raw `Authorization` tokens into logs, issues, or local reproductions.

# REST API

**Status:** Implemented (`v1`)
**Owner:** Go Gateway (`cmd/go-gateway`, `internal/go/gateway/http.go`)
**Default local address:** `http://127.0.0.1:8080`

All public application routes are versioned under `/api/v1`. Protected routes require `Authorization: Bearer <access-token>`, validated by the Go Identity service over internal gRPC (`ValidateToken`). The Gateway never accepts arbitrary client-supplied player IDs on protected endpoints.

## Headers and Request Limits

- **Correlation:** `X-Request-ID` is accepted (up to 128 characters) and echoed back on every response; if omitted or oversized, the Gateway generates a UTC timestamp-based request ID.
- **Tracing:** Inbound `traceparent` and `X-Protocol-Version` headers are propagated through the provider-neutral trace context.
- **Body validation:** JSON request bodies are bounded to **16 KiB** and unknown fields are rejected (`DisallowUnknownFields`).
- **Rate limiting:** `POST /api/v1/auth/register` and `POST /api/v1/auth/login` are rate-limited per client address (default **10 attempts/minute**, configurable via `SESSIONFORGE_AUTH_RATE_LIMIT`).

## Endpoints

### Operations (Unauthenticated)

| Method | Path | Success Status | Description |
| --- | --- | --- | --- |
| `GET` | `/health/live` | `200 OK` | Liveness check (`{"status":"live"}`) |
| `GET` | `/health/ready` | `200 OK` | Readiness check (`{"status":"ready"}`) |
| `GET` | `/metrics` | `200 OK` | Provider-neutral JSON request/error/latency counters |

### Authentication

| Method | Path | Auth | Success Status | Description |
| --- | --- | --- | --- | --- |
| `POST` | `/api/v1/auth/register` | Public (rate-limited) | `201 Created` | Register a local account and issue an HS256 JWT |
| `POST` | `/api/v1/auth/login` | Public (rate-limited) | `200 OK` | Authenticate credentials and issue an HS256 JWT |
| `POST` | `/api/v1/auth/logout` | Bearer JWT | `204 No Content` | Revoke the presented access token (`jti`) in Identity |
| `GET` | `/api/v1/auth/me` | Bearer JWT | `200 OK` | Return authenticated `player_id` and `role` from token claims |

### Matchmaking & Session Lookup

| Method | Path | Auth | Success Status | Description |
| --- | --- | --- | --- | --- |
| `POST` | `/api/v1/matchmaking/tickets` | Bearer JWT | `202 Accepted` | Enqueue an idempotent matchmaking ticket for a `game_mode` |
| `GET` | `/api/v1/matchmaking/tickets/{ticketID}` | Bearer JWT | `200 OK` | Inspect ticket status and assigned room/session endpoint |
| `DELETE` | `/api/v1/matchmaking/tickets/{ticketID}` | Bearer JWT | `200 OK` / `204 No Content` | Cancel a queued matchmaking ticket |
| `GET` | `/api/v1/sessions/{roomID}` | Bearer JWT | `200 OK` | Query room session metadata (`room_id`, `endpoint`, `max_players`) |

## Request & Response Examples

### Register / Login

```bash
curl -sS -X POST http://127.0.0.1:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"player1@example.com","password":"strong-local-password"}'
```

Response (`201 Created` on register, `200 OK` on login):

```json
{
  "access_token": "<jwt>",
  "token_type": "Bearer",
  "player_id": "player-uuid",
  "role": "player"
}
```

### Enqueue Matchmaking Ticket

```bash
curl -sS -X POST http://127.0.0.1:8080/api/v1/matchmaking/tickets \
  -H "Authorization: Bearer <jwt>" \
  -H "Content-Type: application/json" \
  -d '{"game_mode":"coop-dungeon"}'
```

Response (`202 Accepted`):

```json
{
  "ticket_id": "ticket-1",
  "player_id": "player-uuid",
  "game_mode": "coop-dungeon",
  "status": "TICKET_STATUS_QUEUED"
}
```

Once matched (`GET /api/v1/matchmaking/tickets/{ticketID}`), `status` becomes `TICKET_STATUS_ASSIGNED` and includes `room_id` and `session_endpoint` (for example, `ws://127.0.0.1:9000`).

## Error Format

Error responses return a generic JSON payload without internal stack traces or credential details. Correlation is carried in the `X-Request-ID` response header.

```json
{
  "error": "authentication required"
}
```

| HTTP Status | Typical Causes |
| --- | --- |
| `400 Bad Request` | Malformed JSON, unknown field, body > 16 KiB, invalid input |
| `401 Unauthorized` | Missing, invalid, expired, or revoked Bearer JWT; invalid login credentials |
| `404 Not Found` | Matchmaking ticket or requested resource not found |
| `409 Conflict` | Email already registered or active matchmaking ticket already exists |
| `429 Too Many Requests` | Auth rate limit exceeded for client address |
| `502 Bad Gateway` | Unexpected downstream gRPC failure |
| `503 Service Unavailable` | Downstream Identity, Matchmaking, or Session service unreachable or timed out |

> **Planned extension:** Public player progression and inventory query routes (e.g., `/api/v1/players/me`) and structured machine-readable error codes remain planned additions once Progression and Economy expose read APIs.

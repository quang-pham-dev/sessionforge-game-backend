# REST API

**Status:** Proposed contract surface

All public routes are versioned under `/api/v1`. Protected routes require
`Authorization: Bearer <access-token>`.

## Initial endpoints

| Method | Path | Purpose |
|---|---|---|
| POST | `/api/v1/auth/register` | Create a local development account |
| POST | `/api/v1/auth/login` | Issue an access token |
| GET | `/api/v1/players/me` | Read the authenticated player profile |
| POST | `/api/v1/matchmaking/tickets` | Enqueue a match ticket |
| DELETE | `/api/v1/matchmaking/tickets/:id` | Cancel a ticket |
| GET | `/api/v1/matchmaking/tickets/:id` | Read ticket status |
| GET | `/health` | Liveness |
| GET | `/ready` | Dependency-aware readiness |

The gateway returns a session endpoint only after matchmaking assigns a room.
It does not accept arbitrary player IDs for protected operations.

## Error shape

```json
{
  "code": "MATCH_TICKET_ALREADY_ACTIVE",
  "message": "The player already has an active matchmaking ticket",
  "request_id": "..."
}
```

Error codes are stable contract identifiers; human messages may evolve.

# Internal gRPC Contracts

**Status:** Implemented (`v1`)
**Source of truth:** [`contracts/proto/sessionforge/`](../../contracts/proto/sessionforge/)

Internal service-to-service communication uses versioned Protobuf gRPC contracts. Generated Go bindings live in [`internal/go/contracts/`](../../internal/go/contracts/) and Rust bindings are generated via [`crates/contracts/`](../../crates/contracts/).

## Service Topology

| Service | Proto Package | Owner | Default Compose Address | Primary Caller |
| --- | --- | --- | --- | --- |
| `IdentityService` | `sessionforge.auth.v1` | Go Identity (`cmd/go-identity`) | `identity:7001` | Go Gateway |
| `MatchmakingService` | `sessionforge.matchmaking.v1` | Rust Matchmaking (`services/rust/matchmaking`) | `matchmaking:7002` | Go Gateway |
| `SessionService` | `sessionforge.session.v1` | Rust Session (`services/rust/session`) | `session:7003` | Go Gateway |

## Shared Common Types

Defined in [`contracts/proto/sessionforge/common/v1/common.proto`](../../contracts/proto/sessionforge/common/v1/common.proto):

- `RequestContext` — carries `request_id`, verified `player_id`, `room_id`, `protocol_version`, and `sent_at` timestamp.
- `Position` — 2D coordinates (`x`, `y`).
- `PlayerRef` — canonical `player_id` reference.
- `ErrorStatus` — structured `code`, `message`, and `request_id`.

## `IdentityService` (`sessionforge.auth.v1`)

Defined in [`auth.proto`](../../contracts/proto/sessionforge/auth/v1/auth.proto). Owns credential verification, token validation, and PostgreSQL-backed token revocation.

| RPC Method | Request | Response | Notes |
| --- | --- | --- | --- |
| `Register` | `RegisterRequest` | `RegisterResponse` | Creates an account and returns `PlayerIdentity`, `access_token`, and `expires_at_unix` |
| `Login` | `LoginRequest` | `LoginResponse` | Verifies password hash and issues an access token |
| `ValidateToken` | `ValidateTokenRequest` | `ValidateTokenResponse` | Validates JWT signature, expiry, and revocation status (fails closed if DB unavailable) |
| `RevokeToken` | `RevokeTokenRequest` | `RevokeTokenResponse` | Records token `jti` revocation until expiration |

## `MatchmakingService` (`sessionforge.matchmaking.v1`)

Defined in [`matchmaking.proto`](../../contracts/proto/sessionforge/matchmaking/v1/matchmaking.proto). Owns idempotent ticket queuing and 2-to-4 player room assignment backed by Redis.

| RPC Method | Request | Response | Notes |
| --- | --- | --- | --- |
| `Enqueue` | `EnqueueRequest` | `EnqueueResponse` | Idempotently enqueues a `MatchTicket` for `game_mode` using authenticated `RequestContext.player_id` |
| `GetTicket` | `GetTicketRequest` | `GetTicketResponse` | Returns ticket status (`QUEUED`, `ASSIGNED`, `CANCELLED`, `EXPIRED`) plus `room_id` and `session_endpoint` when assigned |
| `CancelTicket` | `CancelTicketRequest` | `CancelTicketResponse` | Cancels an active queued ticket owned by the authenticated player |

## `SessionService` (`sessionforge.session.v1`)

Defined in [`session.proto`](../../contracts/proto/sessionforge/session/v1/session.proto). Exposes room session metadata to the Gateway and defines shared session command/snapshot proto messages (`JoinRoomRequest`, `GameCommand`, `GameSnapshot`, `SessionEvent`).

| RPC Method | Request | Response | Notes |
| --- | --- | --- | --- |
| `GetSessionInfo` | `GetSessionInfoRequest` | `GetSessionInfoResponse` | Returns `room_id`, public WebSocket `endpoint`, and `max_players` |

## Client Call Behavior & Error Mapping

- Go Gateway calls use bounded per-RPC timeouts configured via `SERVICE_CALL_TIMEOUT` (default `2s`) and `SERVICE_RETRY_BUDGET` (default `1`).
- gRPC status codes are translated cleanly at the HTTP edge:
  - `InvalidArgument` → `400 Bad Request`
  - `AlreadyExists` → `409 Conflict`
  - `NotFound` → `404 Not Found`
  - `Unavailable` / `DeadlineExceeded` → `503 Service Unavailable`
  - Other codes → `502 Bad Gateway`

## Verification

Whenever any `.proto` file changes, regenerate bindings and verify lint/reproducibility:

```bash
./scripts/check-generated.sh
./contracts/verify-contracts.sh
```

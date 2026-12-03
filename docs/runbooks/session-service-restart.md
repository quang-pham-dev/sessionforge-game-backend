# Runbook: Session Service Restart

**Status:** Implemented (in-memory MVP session state)

The MVP keeps active room simulation state in Rust process memory ([ADR 0005](../adr/0005-storage-ownership.md)). Restarting `session` therefore disconnects active players and terminates in-flight rooms.

## Prerequisites

- Confirm whether active rooms are running and whether a restart is planned maintenance or incident recovery.
- Understand that **cross-node room recovery is not an MVP feature** and must not be assumed.

## Procedure

1. **Stop admitting new rooms** at the routing/matchmaking boundary where possible.
2. **Capture active context:** inspect session `/metrics` (`:8083`) and logs to record affected `room_id`s and any pending terminal event publications.
3. **Allow graceful drain:** send `SIGTERM` so the Rust Session service stops accepting new work and drains active connections for up to **10 seconds** (allowing completed rooms to finish publishing terminal events to Kafka).
4. **Restart the service** and wait for readiness (`:8083/health/ready` and gRPC `:7003`):
   ```bash
   docker compose --env-file .env -f deployments/docker-compose.yml restart session
   make readiness
   ```
5. **Verify matchmaking health** and confirm stale endpoints are not handed out to new tickets.
6. **Run post-restart verification:** execute `make test-e2e` or the Docker co-op integration profile (`SESSIONFORGE_COOP_DUNGEON_INTEGRATION=1`) to confirm join, reconnect, and terminal Kafka publication succeed.

## Failure Signals

- Clients receive WebSocket disconnects or `invalid_reconnect_token` / `not_in_room` after an unexpected crash.
- Terminal result events missing in Kafka for rooms interrupted mid-match (clients must re-match; no partial rewards are granted).

## Rollback & Recovery Notes

- If a newly deployed session binary causes crashes or protocol errors, roll back to the previous immutable GHCR image tag/digest and re-verify readiness ([`docs/operations/disaster-recovery.md`](../operations/disaster-recovery.md)).

# Runbook: Dependency Failure

**Status:** Implemented

Use this runbook when PostgreSQL, Redis, or Kafka becomes unreachable or fails health checks.

## Prerequisites

- Access to Docker Compose (local) or orchestrator logs/readiness probes.
- Never paste production credentials or `.env` contents into tickets or logs.

## Diagnosis & Procedure

1. **Identify the failing dependency** via readiness checks:
   ```bash
   make readiness
   curl -sS http://127.0.0.1:8080/health/ready
   curl -sS http://127.0.0.1:8081/health/ready
   ```
2. **Inspect container logs** for the unhealthy dependency and affected services:
   ```bash
   docker compose --env-file .env -f deployments/docker-compose.yml logs --tail=100 postgres redis kafka
   ```
3. **Confirm configuration** (host, port, credentials, Docker network, disk/memory caps).
4. **Restart only the failed dependency** when safe:
   ```bash
   docker compose --env-file .env -f deployments/docker-compose.yml restart <postgres|redis|kafka>
   ```
5. **Re-verify dependency readiness** before restarting dependent Go/Rust services.

## Service-Specific Impact & Recovery

| Failed Dependency | Observed Failure Signal | Safe Recovery |
| --- | --- | --- |
| **PostgreSQL** | Identity fails closed (`401`); Progression/Economy stop applying results | Restore PostgreSQL connectivity first; verify migrations and `processed_game_events`; re-run readiness |
| **Redis** | Matchmaking `/health/ready` (`:8082`) fails Redis ping; ticket calls return `503` | Restart Redis; ephemeral queued tickets may be lost and clients safely re-enqueue |
| **Kafka** | Session publisher errors; Progression/Economy consumer lag increases | Restore Kafka broker; inspect retry/DLQ topics via [`kafka-consumer-recovery.md`](kafka-consumer-recovery.md) before replaying |

## Safety & Cleanup

- **Never delete volumes (`docker compose down -v`) or reset databases as a first response.** Destructive cleanup requires explicit scope and a backup/recovery check ([`docs/operations/disaster-recovery.md`](../operations/disaster-recovery.md)).

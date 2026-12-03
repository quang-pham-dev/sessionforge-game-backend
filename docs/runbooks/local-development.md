# Runbook: Local Development

**Status:** Implemented

## Prerequisites

- Docker and Docker Compose v2+ are running.
- Go `1.26+` and Rust `stable` match [`docs/development/setup.md`](../development/setup.md).
- `.env` is copied from [`.env.example`](../../.env.example) and contains development-only values.

## Procedure

1. Build and start the full Compose stack:
   ```bash
   ./scripts/start-dev.sh
   ```
2. Verify that PostgreSQL, Redis, Kafka, and all six services report healthy:
   ```bash
   make readiness
   ```
3. Run the automated Docker-backed readiness, co-op dungeon, and headless end-to-end flow:
   ```bash
   make test-e2e-docker
   ```
   *(Set `SESSIONFORGE_DOCKER_E2E_KEEP_STACK=1` to keep the Compose stack running after the test exits.)*
4. Or run the deterministic offline headless scenario without Docker:
   ```bash
   make test-e2e
   ```
5. Stop and clean up the local stack when finished:
   ```bash
   ./scripts/stop-dev.sh
   ```

The Docker-backed co-op profile uses the host-published session endpoint at `ws://127.0.0.1:9000` and verifies registration, matchmaking, WebSocket auth and join, reconnect snapshot recovery, invalid-command rejection, terminal completion, and durable rewards for both players.

## Kafka Result-Flow Verification

The Compose stack creates `sessionforge.dungeon-results.v1`, `.retry`, and `.dlq` via the one-shot `kafka-init` service. Verify the real Kafka adapter against a running stack:

```bash
KAFKA_BROKERS=localhost:9092 \
SESSIONFORGE_KAFKA_INTEGRATION=1 \
go test ./tests/integration -run TestKafkaResultsAreAppliedExactlyOnceAcrossDuplicateDelivery -count=1 -v
```

This test publishes the same terminal room event twice and verifies exactly one logical progression/reward application, including across consumer group restarts via `processed_game_events`.

## Failure Signals & Cleanup

- If `make readiness` shows an unhealthy service, inspect logs via `docker compose --env-file .env -f deployments/docker-compose.yml logs <service>` and consult [`dependency-failure.md`](dependency-failure.md).
- Always clean up with `./scripts/stop-dev.sh`; avoid `docker compose down -v` unless you intentionally want to wipe local PostgreSQL data.

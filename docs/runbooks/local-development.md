# Runbook: Local Development

## Preconditions

- Docker and Docker Compose are available.
- Go, Rust, and protobuf tooling match repository requirements.
- `.env` is copied from `.env.example` and contains development-only values.

## Procedure

1. Run `./scripts/start-dev.sh` to build and start the complete Compose stack.
2. Run `make readiness` and confirm PostgreSQL, Redis, and Kafka are ready.
3. Run migrations and contract generation.
4. Run the readiness and Docker-backed co-op integration profiles.
5. Run the deterministic headless client scenario with `make test-e2e`.
6. Run `./scripts/stop-dev.sh` after the test.

The Docker-backed co-op profile uses the host-published session endpoint at
`ws://127.0.0.1:9000` and verifies registration, matchmaking, WebSocket auth
and join, reconnect snapshot recovery, invalid-command rejection, terminal
completion, and durable rewards for both players.

Use `make test-e2e-docker` to run the reproducible Docker-backed readiness and
co-op profiles followed by the deterministic headless checks. The script
stops the Compose stack on exit unless `SESSIONFORGE_DOCKER_E2E_KEEP_STACK=1`
is set.

## Kafka result-flow verification

The Compose stack creates the result, retry, and dead-letter topics through the
one-shot `kafka-init` service. Verify the real Kafka adapter with:

```bash
KAFKA_BROKERS=localhost:9092 \\
SESSIONFORGE_KAFKA_INTEGRATION=1 \\
go test ./tests/integration -run TestKafkaResultsAreAppliedExactlyOnceAcrossDuplicateDelivery -count=1 -v
```

The test publishes the same room terminal event twice and expects one logical
progression/reward application. A consumer group restart must preserve the
same idempotency result through `processed_game_events`.

## Expected result

The headless client completes a two-player dungeon and verifies one durable
reward application.

# Runbook: Local Development

## Preconditions

- Docker and Docker Compose are available.
- Go, Rust, and protobuf tooling match repository requirements.
- `.env` is copied from `.env.example` and contains development-only values.

## Procedure

1. Run `make infra-up`.
2. Run `make readiness` and confirm PostgreSQL, Redis, and Kafka are ready.
3. Run migrations and contract generation.
4. Start gateway, platform services, matchmaking, and session services.
5. Run the headless client scenario.
6. Run `make infra-down` after the test.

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

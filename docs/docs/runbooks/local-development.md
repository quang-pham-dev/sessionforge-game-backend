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

## Expected result

The headless client completes a two-player dungeon and verifies one durable
reward application.

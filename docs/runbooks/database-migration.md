# Runbook: Database Migration

**Status:** Implemented (`migrations/postgres/`)

PostgreSQL migrations live in [`migrations/postgres/`](../../migrations/postgres/) and are embedded via `embed.go` for startup application by owning Go services (`001_identity.sql`, `002_progression_economy.sql`, `003_auth_revocations.sql`).

## Prerequisites

- Confirm which service owns the target table ([`docs/architecture/data-ownership.md`](../architecture/data-ownership.md)). No migration may couple another service to private tables.
- Have a disposable local PostgreSQL instance running (`make infra-up` or `./scripts/start-dev.sh`).

## Procedure

1. Review the SQL migration for idempotency, indexes, constraints, and expand/contract compatibility with the currently deployed binary.
2. Apply and test against a fresh disposable local PostgreSQL database first.
3. Start the owning service (`go-identity`, `go-progression`, or `go-economy`) and verify its `/health/ready` endpoint returns `200 OK`.
4. Run the relevant repository and integration tests (e.g., `tests/integration/postgres_identity_test.go`, `tests/integration/kafka_results_test.go`).
5. Record the migration filename, target environment, and verification output in the release/PR notes.

## Failure Signals

- Owning service exits during startup or never exposes `/health/ready`.
- Identity token validation fails closed (`401 authentication required` on valid JWTs) if `003_auth_revocations.sql` is missing.
- Progression/economy consumer fails to record `processed_game_events`.

## Rollback & Safety

- Migrations must be **forward-only** and expand/contract compatible in shared/production environments so application rollbacks do not require destructive down-migrations.
- If a migration is destructive or fails mid-rollout, halt the deployment and restore from the pre-migration PostgreSQL backup per [`docs/operations/disaster-recovery.md`](../operations/disaster-recovery.md).

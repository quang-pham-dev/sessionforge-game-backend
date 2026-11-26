# Runbooks

Runbooks describe operational procedures with observable checks and safe
recovery steps. They are written for local development first and may later gain
production variants.

## Runbooks

- `local-development.md` — start, verify, and stop the local stack.
- `dependency-failure.md` — diagnose PostgreSQL, Redis, or Kafka readiness failures.
- `kafka-consumer-recovery.md` — inspect lag, retry failed events, and verify idempotency.
- `session-service-restart.md` — understand active-room impact and safe restart behavior.
- `database-migration.md` — apply and verify PostgreSQL migrations.

Each runbook must include prerequisites, commands, expected output, failure
signals, recovery, and rollback/cleanup notes.

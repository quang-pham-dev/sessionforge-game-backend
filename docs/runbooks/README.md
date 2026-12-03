# Runbooks

Runbooks provide repeatable operational procedures with observable checks, failure signals, and safe recovery steps.

## Runbook Index

| Runbook | When to Use |
| --- | --- |
| [`local-development.md`](local-development.md) | Starting, verifying, and stopping the local Compose stack and Kafka flow |
| [`authentication.md`](authentication.md) | Verifying JWT configuration, PostgreSQL revocations, and diagnosing `401` outages |
| [`database-migration.md`](database-migration.md) | Applying, verifying, and rolling out forward-only PostgreSQL migrations |
| [`dependency-failure.md`](dependency-failure.md) | Diagnosing and recovering PostgreSQL, Redis, or Kafka readiness failures |
| [`kafka-consumer-recovery.md`](kafka-consumer-recovery.md) | Inspecting consumer lag, retry/DLQ events, and safely replaying terminal results |
| [`session-service-restart.md`](session-service-restart.md) | Handling active-room impact during Rust Session restarts |

Each runbook documents prerequisites, verification commands, expected signals, recovery actions, and rollback/cleanup safety rules.

# Deployment Boundaries

The MVP supports local Docker Compose first. A future single-host deployment
may run Go services, Rust services, PostgreSQL, Redis, and Kafka separately.

The provider-neutral reference is in
[`deployments/production/`](../../deployments/production/README.md). It
documents secret injection, TLS/platform boundaries, service discovery,
persistence backups, Kafka retention, room placement, and failure recovery.
Cloud-provider-specific instructions belong in separate documents and must not
leak provider credentials. See
[`disaster-recovery.md`](disaster-recovery.md) for backup, restore, and
rollback sequencing.

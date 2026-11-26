---
name: sessionforge-go
description: Use when implementing Go gateway, identity, progression, economy, inventory, persistence, Kafka consumers, or platform APIs in SessionForge.
---

# SessionForge Go Practices

- Keep one Go module for the repository; do not create one module per service.
- Organize each service around its domain ownership, not shared database models.
- Keep handlers thin, validate at the boundary, and put business invariants in services.
- Use context-aware database and RPC calls with explicit timeouts at external boundaries.
- Make durable mutations transactional and event consumers idempotent by event ID.
- Return stable API error codes; do not expose database or credential details.
- Prefer table-driven tests and integration tests against real PostgreSQL/Redis/Kafka where behavior depends on them.
- Run `gofmt`, `go vet`, and the repository's Go test command before handoff.
- Do not use client-provided player IDs or results as authorization or truth.

# SessionForge Documentation Hub

This directory is the canonical documentation source of truth for **SessionForge Game Backend**. All documentation is maintained in English so contributors, game developers, and operators can understand, verify, and extend the framework.

## Start by Role

| Role | Recommended Reading Path |
| --- | --- |
| **New Contributor** | [`prd.md`](prd.md) → [`architecture/system-overview.md`](architecture/system-overview.md) → [`development/setup.md`](development/setup.md) → [`development/testing.md`](development/testing.md) → [`CONTRIBUTING.md`](../CONTRIBUTING.md) |
| **Game Developer** | [`api/rest.md`](api/rest.md) → [`api/realtime.md`](api/realtime.md) → [`development/game-mode-guide.md`](development/game-mode-guide.md) → [`reference/glossary.md`](reference/glossary.md) |
| **Operator / SRE** | [`operations/health-and-readiness.md`](operations/health-and-readiness.md) → [`operations/observability.md`](operations/observability.md) → [`operations/deployment.md`](operations/deployment.md) → [`operations/disaster-recovery.md`](operations/disaster-recovery.md) → [`runbooks/`](runbooks/README.md) |
| **Coding Agent** | [`AGENTS.md`](../AGENTS.md) (or [`CLAUDE.md`](../CLAUDE.md)) → [`prd.md`](prd.md) → [`architecture/`](architecture/README.md) → [`adr/`](adr/README.md) |

## Documentation Hierarchy

```text
PRD (Product source of truth)
 ├── Architecture (System shape, boundaries, data ownership, runtime & event models)
 │    └── ADRs (Durable decisions, alternatives, consequences, supersession history)
 ├── API & Protocol Contracts (REST, gRPC, WebSocket, Kafka, compatibility rules)
 ├── Development Guides (Setup, testing matrix, adding a GameMode, contracts, debugging)
 ├── Operations & Runbooks (Health, observability, benchmarks, security, deployment, recovery)
 └── Reference & Design Records (Glossary, historical specs and implementation plans)
```

## Directory Map

| Section | Contents |
| --- | --- |
| [`prd.md`](prd.md) | Product vision, principles, target users, MVP scope, and milestone roadmap |
| [`architecture/`](architecture/README.md) | System overview, service boundaries, data ownership, runtime flows, realtime & event models |
| [`adr/`](adr/README.md) | Accepted Architecture Decision Records (`0001`–`0005`) and ADR template |
| [`api/`](api/README.md) | Public REST, internal gRPC, realtime WebSocket protocol, Kafka events, compatibility |
| [`development/`](development/README.md) | Local toolchain setup, testing strategy, adding a `GameMode`, contract workflow, debugging |
| [`operations/`](operations/README.md) | Health/readiness, observability, capacity, performance baselines, deployment, security, DR |
| [`runbooks/`](runbooks/README.md) | Actionable procedures for local dev, auth, DB migrations, dependency/Kafka/session recovery |
| [`reference/`](reference/README.md) | Canonical glossary and conceptual terminology |
| [`superpowers/`](superpowers/README.md) | Historical design specifications and task-by-task implementation plans |

## Documentation Rules

1. Update public contract, architecture, and runbook documentation in the same change as behavior changes.
2. Add a new ADR whenever a change alters a service boundary, contract model, persistence owner, or operational invariant.
3. Keep examples runnable against the current repository or explicitly mark them as planned/illustrative.
4. State scope, status, and assumptions clearly; never advertise unverified runtime guarantees.

## Status Vocabulary

- **Proposed** — open for review; not yet binding.
- **Accepted** — approved and binding for implementation.
- **Implemented** — built and verified in the repository.
- **Superseded** — replaced by a newer document or ADR.

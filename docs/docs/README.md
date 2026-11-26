# Project Documentation

This directory is the documentation source of truth for the project. The
documentation is written in English so contributors from different backgrounds
can learn from and extend the framework.

## Documentation hierarchy

```text
PRD
 ├── Architecture
 │    └── ADRs explain important alternatives and decisions
 ├── API and protocol contracts
 ├── Development and testing guides
 ├── Runbooks and operations guides
 └── Reference material and implementation plans
```

## Directory map

- [`prd.md`](prd.md) — product vision, users, requirements, scope, and success criteria.
- [`architecture/`](architecture/README.md) — system shape, service boundaries, data ownership, and runtime flows.
- [`adr/`](adr/README.md) — durable architectural decisions and rejected alternatives.
- [`api/`](api/README.md) — public REST, internal RPC, WebSocket, and Kafka contract documentation.
- [`development/`](development/README.md) — contributor workflow, testing, and adding a new game mode.
- [`runbooks/`](runbooks/README.md) — local development and failure-recovery procedures.
- [`operations/`](operations/README.md) — observability, health, deployment, and capacity guidance.
- [`reference/`](reference/README.md) — glossary and conceptual reference material.
- [`superpowers/`](superpowers/) — design specifications and implementation plans used during project development.

## Documentation rules

1. Every public behavior must be documented before implementation or in the same change.
2. Every cross-service decision must have an ADR when it changes a boundary, contract, or operational assumption.
3. Examples must be runnable or clearly marked as illustrative.
4. A document must state its scope, assumptions, and status.
5. Do not hide unresolved product decisions in implementation details.

## Status vocabulary

- **Proposed** — open for review.
- **Accepted** — approved and binding for implementation.
- **Implemented** — verified in the repository.
- **Superseded** — replaced by a newer document or ADR.

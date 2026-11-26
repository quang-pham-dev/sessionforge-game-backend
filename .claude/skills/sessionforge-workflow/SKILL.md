---
name: sessionforge-workflow
description: Use when working on SessionForge to enforce repository-grounded exploration, plan-first changes, TDD, contract-aware implementation, and evidence-based verification.
---

# SessionForge Workflow

Use this skill for feature work, bug fixes, architecture changes, service
scaffolding, protocol changes, and operational changes in SessionForge.

## Before editing

1. Read `AGENTS.md`.
2. Read `docs/prd.md` and the relevant architecture/ADR/API documents.
3. Inspect the actual repository with `rg --files` and focused `rg` searches.
4. Identify the owning service, data owner, contract, and runtime boundary.
5. If more than one service or contract changes, update or create an
   implementation plan under `docs/superpowers/plans/`.

## Implementation loop

1. Write a focused failing test for the desired behavior.
2. Run it and confirm the failure is caused by the missing behavior.
3. Implement the smallest change.
4. Run the focused test, then the full relevant Go or Rust suite.
5. Run formatting, linting, contract generation, and security checks.
6. Update docs and ADRs when the public behavior or architecture changes.

## Evidence rules

- Compilation is not runtime proof.
- Unit tests do not prove PostgreSQL, Redis, Kafka, or WebSocket behavior.
- Mark infrastructure-dependent checks as unverified when dependencies are unavailable.
- Never hide a failing test or downgrade an integration failure to a warning.

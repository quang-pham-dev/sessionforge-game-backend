---
name: sessionforge-docs
description: Use when changing SessionForge PRD, architecture, ADR, API, runbook, operations, or contributor documentation.
---

# SessionForge Documentation Practices

- Write documentation in English.
- Keep `docs/prd.md` as the product source of truth.
- Use architecture docs for current target behavior and ADRs for decisions,
  alternatives, consequences, and supersession history.
- Update API docs with any public contract change.
- Update runbooks when startup, recovery, migration, or failure behavior changes.
- Include status (`Proposed`, `Accepted`, `Implemented`, or `Superseded`) where useful.
- Do not document unverified runtime behavior as supported.

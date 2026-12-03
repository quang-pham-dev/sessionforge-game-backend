# Contributing to SessionForge Game Backend

Thank you for contributing. Read the [PRD](docs/prd.md), architecture docs,
and `AGENTS.md` before changing service boundaries.

## Development workflow

1. Start from a focused issue and update the relevant English documentation or
   ADR when a boundary changes.
2. Write a failing test before production code for behavior changes.
3. Keep Go and Rust services contract-first; do not share database ownership
   across services.
4. Run `make check-foundation`, `make test`, and `make test-e2e` when the
   environment supports them. Use the narrowest relevant checks while
   iterating and report any environment-dependent check explicitly.
5. Keep commits focused, generated protobuf output reproducible, and secrets
   out of commits.

## Pull requests

Explain the behavior change, affected contracts, tests run, infrastructure
requirements, and known verification limits. New protocol fields require
compatibility notes and a versioning decision. Do not include secrets, local
logs, generated build output, or unrelated formatting changes.

## Issues and labels

Use `bug` for reproducible incorrect behavior, `security` for private
vulnerabilities, `good first issue` for bounded tasks with a clear test seam,
and `game-mode` for new deterministic gameplay modes. A good first issue must
state the expected behavior, affected package, and verification command.

New modes should follow [`docs/development/game-mode-guide.md`](docs/development/game-mode-guide.md)
and include registry, replay, validation, and determinism tests.

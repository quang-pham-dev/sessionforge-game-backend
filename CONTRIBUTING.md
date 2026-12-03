# Contributing to SessionForge Game Backend

Thank you for contributing to **SessionForge**! By participating in this project, you agree to abide by our [Code of Conduct](CODE_OF_CONDUCT.md).

## Before You Start

Read these documents before changing service boundaries or public contracts:

1. [Product Requirements (`docs/prd.md`)](docs/prd.md)
2. [Architecture Overview & Boundaries (`docs/architecture/`)](docs/architecture/README.md)
3. [Accepted ADRs (`docs/adr/`)](docs/adr/README.md)
4. [Development Setup (`docs/development/setup.md`)](docs/development/setup.md)
5. [`AGENTS.md`](AGENTS.md) if you are using a coding agent

## Architecture Invariants

Every contribution must preserve these core boundaries:

- **Go** owns gateway, identity, progression, economy, and durable Kafka result consumers.
- **Rust** owns matchmaking, active room state, tick loops, WebSocket transport, reconnect, and `GameMode` crates.
- **No cross-service database reads:** services interact only through versioned gRPC contracts or Kafka events.
- **Server authority:** clients submit intent; the server decides positions, damage, rewards, and outcomes.
- **Contracts first:** edit `.proto` files under `contracts/proto/` and regenerate; never hand-edit generated stubs.

## Development Workflow

1. **Fork & branch** from `main` using a descriptive branch name (e.g., `feat/arena-game-mode`, `fix/reconnect-token-expiry`, `docs/api-examples`).
2. **Start from a focused issue** (or open one first for architectural or contract changes).
3. **Write a failing test first** for behavior changes or bug fixes.
4. **Implement the smallest clean change** that satisfies the contract and tests.
5. **Run verification checks** before opening your pull request:
   ```bash
   make format
   make test
   make test-e2e
   go vet ./...
   cargo clippy --workspace --all-targets -- -D warnings
   ```
   - If you modified `.proto` files, also run:
     ```bash
     ./scripts/check-generated.sh
     ./contracts/verify-contracts.sh
     ```
   - If you modified PostgreSQL, Redis, Kafka, or WebSocket runtime behavior, also run `make test-e2e-docker` (or the relevant opt-in integration tests in [`docs/development/testing.md`](docs/development/testing.md)).
6. **Update documentation in English** in the same PR when public contracts, setup commands, architecture, or operational runbooks change. Add an ADR in [`docs/adr/`](docs/adr/README.md) whenever a service boundary, storage owner, or protocol model changes.

## Adding a New `GameMode`

New gameplay modes should live in an isolated crate using `sessionforge-game-runtime` and follow [`docs/development/game-mode-guide.md`](docs/development/game-mode-guide.md). Every `GameMode` PR must include:

- `RegisteredMode` metadata and explicit versioning in `ModeRegistry`
- Validation tests for invalid/out-of-turn commands without state mutation
- Determinism and `ReplayLog::state_hash()` tests for identical seeds and command sequences

## Pull Request Guidelines

Fill out [`.github/PULL_REQUEST_TEMPLATE.md`](.github/PULL_REQUEST_TEMPLATE.md) completely:

- Explain the motivation, behavior change, and any contract or compatibility impact.
- List the exact test commands executed and explicitly note any infrastructure-dependent checks that could not run in your environment.
- Keep commits focused and free of secrets, `.env` files, local logs, generated build output, or unrelated formatting churn.

## Issues and Labels

| Label | Usage |
| --- | --- |
| `bug` | Reproducible incorrect behavior with commands and expected vs. actual output |
| `enhancement` | Framework improvements with clear API, compatibility, and operational impact |
| `game-mode` | New deterministic gameplay modes or runtime extensions |
| `good first issue` | Bounded tasks with a clear test seam, affected package, and verification command |
| `documentation` | Docs, ADR, API specification, or runbook improvements |

> **Security issues:** Do **not** open a public GitHub issue for security vulnerabilities. Follow [`SECURITY.md`](SECURITY.md) instead.

# SessionForge Agent Instructions

This file is the project-level operating contract for coding agents. Claude
Code should read this file through `CLAUDE.md`; Codex-compatible agents should
read it directly.

## Mission

Build SessionForge as an open-source, engine-neutral authoritative multiplayer
game backend framework. The first vertical slice is a two-to-four-player,
room-based co-op dungeon using Go platform services and Rust realtime services.

## Source of truth

Read documents in this order before making a product or architecture decision:

1. `docs/prd.md`
2. Relevant files under `docs/architecture/`
3. Relevant accepted ADRs under `docs/adr/`
4. Relevant files under `docs/api/`, `docs/development/`, and `docs/runbooks/`
5. The active implementation plan under `docs/superpowers/plans/`

The old `/Users/quangpn/Working-space/game-backend` repository is reference
material only. Do not copy its architecture or code without validating it
against SessionForge documents.

## Mandatory workflow

For any non-trivial change:

1. Explore the repository with `rg --files`, `rg`, and focused file reads.
2. State the affected PRD/architecture/ADR requirements.
3. Write or update a plan before implementation when the change spans files or services.
4. Write a failing test before production behavior code.
5. Implement the smallest change that makes the test pass.
6. Run focused tests, then the relevant full language suite.
7. Run formatting, linting, contract-generation checks, and security checks.
8. Update API/architecture/runbook documentation in the same change when behavior changes.
9. Report exactly what was verified and what could not run.

Do not claim a service is working based only on compilation. Runtime, dependency,
WebSocket, Kafka, and end-to-end claims require the corresponding evidence.

## Architecture invariants

- Go owns identity, gateway, player/progression, economy/inventory, and durable result processing.
- Rust owns matchmaking, active room state, ticks, command validation, snapshots, reconnect, and `GameMode` execution.
- PostgreSQL owns durable business state; Redis owns TTL-bound coordination; Kafka carries durable events.
- No service reads another service's database tables.
- Clients submit intent, never authoritative position, damage, rewards, or outcomes.
- Kafka is not a realtime movement or snapshot transport.
- WebSocket is the initial transport; keep the session protocol transport-independent.
- Do not add infrastructure or services without a documented use case and ADR when a boundary changes.

## Safety and scope

- Never commit secrets, tokens, local logs, `.env`, or generated build output.
- Do not run destructive database, Docker, or Git commands without resolving exact targets.
- Do not push, publish, create releases, or open pull requests unless explicitly requested.
- Preserve unrelated user changes.

## Skill routing

Use the project skills under `.agents/skills/` or `.claude/skills/`:

- `sessionforge-workflow` for discovery, planning, implementation, and verification routing.
- `sessionforge-go` for Go service, API, persistence, and concurrency work.
- `sessionforge-rust` for Rust runtime, async, WebSocket, and session work.
- `sessionforge-game-mode` for authoritative simulation and deterministic game rules.
- `tdd-workflow` for new behavior and refactoring.
- `security-review` for auth, input, tokens, secrets, APIs, and event boundaries.
- `backend-patterns` and `coding-standards` for cross-service design and maintainability.

## Handoff format

Every implementation handoff must include:

- Summary of the change.
- Files changed.
- Tests and commands run.
- Runtime/dependency checks performed.
- Known limitations or unverified boundaries.
- Any ADR or documentation follow-up.

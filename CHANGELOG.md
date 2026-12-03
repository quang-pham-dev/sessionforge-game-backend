# Changelog

All notable changes to **SessionForge Game Backend** are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- End-to-end 2-to-4 player authoritative co-op dungeon vertical slice across Go (`gateway`, `identity`, `progression`, `economy`) and Rust (`matchmaking`, `session`, `headless-client`).
- Versioned Protobuf contracts (`auth.v1`, `matchmaking.v1`, `session.v1`, `events.v1`, `common.v1`) with Buf lint and reproducible generation checks.
- Deterministic `GameMode` runtime (`sessionforge-game-runtime`), versioned `ModeRegistry`, `ReplayLog::state_hash()`, reference `dungeon-mode`, and secondary `example-mode`.
- Reproducible in-process Rust session/matchmaking benchmarks and Docker-backed room load and failure-path tests.
- Provider-neutral production Compose reference (`deployments/production/`), disaster recovery runbook, and automated GHCR release workflow with Trivy scanning, BuildKit provenance, and SBOM attestations.
- Open-source documentation suite including internal gRPC contract docs (`docs/api/rpc.md`), Mermaid architecture/sequence diagrams, PR/Issue templates, and Contributor Covenant v2.1.

### Changed

- Synchronized `README.md`, `docs/api/`, `docs/development/`, `docs/operations/`, `docs/runbooks/`, and `docs/prd.md` with the implemented v1 REST, gRPC, WebSocket, and Kafka contracts.

### Security

- Enforced fail-closed PostgreSQL JWT revocation checks via Identity gRPC (`ValidateToken` / `RevokeToken`), auth rate limiting, bounded JSON/WebSocket frames, and CI scanning (`govulncheck`, Trivy, Gitleaks, `cargo-deny`).

## Release Process

Releases use semantic-version tags in the form `vMAJOR.MINOR.PATCH`:

1. Move entries from `[Unreleased]` into a dated release section in this file.
2. Run the full verification suite (`make test`, `make test-e2e`, `make test-e2e-docker`, `./scripts/verify-release.sh`).
3. Create and push the tag (e.g., `git tag v0.1.0 && git push origin v0.1.0`).
4. The [Release workflow](.github/workflows/release.yml) verifies source, scans images with Trivy, publishes immutable Go/Rust images to GHCR with provenance and SBOM attestations, and generates GitHub release notes.

[Unreleased]: https://github.com/quang-pham-dev/sessionforge-game-backend/compare/main...HEAD

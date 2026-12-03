## Summary

<!-- Briefly describe what this PR changes and why. -->

Fixes #

## Type of Change

- [ ] Bug fix (non-breaking change fixing an issue)
- [ ] New feature / `GameMode` (non-breaking change adding functionality)
- [ ] Contract or protocol change (`.proto`, REST, WebSocket, Kafka)
- [ ] Documentation / ADR / Runbook update
- [ ] Operations, CI, or dependency maintenance
- [ ] Breaking change (explain migration and rollout plan below)

## Architecture & Contract Impact

- **Owning service(s) / crate(s):**
- **Database or schema migration:** None / describe migration
- **Contract / versioning impact:** None / describe `.proto`, REST, WebSocket, or Kafka impact
- **ADR added or updated:** None / link to `docs/adr/XXXX-*.md`

## Verification Evidence

<!-- Report exact commands run and explicitly state any infrastructure-dependent checks that could not run. -->

- [ ] Unit tests (`make test`)
- [ ] Deterministic headless E2E (`make test-e2e`)
- [ ] Formatting & lint (`make format`, `go vet ./...`, `cargo clippy --workspace --all-targets -- -D warnings`)
- [ ] Contract verification (`./scripts/check-generated.sh`, `./contracts/verify-contracts.sh`) — *if contracts changed*
- [ ] Docker-backed integration / E2E (`make test-e2e-docker`) — *if runtime, storage, or transport changed*

```text
Paste concise command output or note any unverified environment boundaries here.
```

## Checklist

- [ ] No secrets, `.env` files, local logs, or generated build artifacts are included
- [ ] Service data-ownership boundaries are preserved (no cross-service table reads)
- [ ] Public behavior, API, or runbook documentation is updated in this PR
- [ ] New behavior includes focused tests (determinism + replay tests for `GameMode` changes)

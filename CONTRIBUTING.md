# Contributing to SessionForge

Read [`AGENTS.md`](AGENTS.md), [`docs/prd.md`](docs/prd.md), and the relevant
architecture and API documentation before making a change.

## Workflow

1. Open or update an issue describing the problem or capability.
2. Explore the current repository and identify the owning service and data boundary.
3. Update the implementation plan when the change spans services or contracts.
4. Write a failing test before production behavior code.
5. Keep changes focused and update documentation in the same change.
6. Run formatting, tests, linting, contract generation, and security checks.
7. Use an ADR for a new service boundary, protocol, persistence, or operational decision.

## Pull requests

Pull requests should explain the behavior change, affected contracts, tests
run, infrastructure requirements, and known verification limits. Do not include
secrets, local logs, generated build output, or unrelated formatting changes.

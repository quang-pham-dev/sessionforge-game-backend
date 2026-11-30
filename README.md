# SessionForge

An open-source authoritative multiplayer game backend framework built with Go
and Rust.

The first vertical slice is a two-to-four-player room-based co-op dungeon.
Go owns platform and durable business services; Rust owns matchmaking and
authoritative realtime sessions.

## Documentation first

Start with [`docs/prd.md`](docs/prd.md), then read:

1. [`docs/architecture/`](docs/architecture/README.md)
2. [`docs/adr/`](docs/adr/README.md)
3. [`docs/api/`](docs/api/README.md)
4. [`docs/development/`](docs/development/README.md)
5. [`AGENTS.md`](AGENTS.md) or [`CLAUDE.md`](CLAUDE.md) when using a coding agent

## Repository status

The repository is being built incrementally from the approved MVP plan. The
first implementation milestone establishes the monorepo, contracts, local
infrastructure, services, and headless end-to-end flow.

## Local vertical slice

Run the deterministic headless scenario with:

```bash
make test-e2e
```

The scenario proves a two-player register-to-room-to-result flow, reconnect
snapshot recovery, a four-player assignment cap, and rejection without state
mutation for an invalid movement command. The small load check runs 100 room
transitions and must complete in under one second on the development machine.

For local dependency services, use `./scripts/start-dev.sh` and clean up with
`./scripts/stop-dev.sh`. Docker-backed readiness is an integration profile;
the headless test itself does not require Kafka, Redis, or PostgreSQL.

## License

Apache-2.0. See [`LICENSE`](LICENSE).

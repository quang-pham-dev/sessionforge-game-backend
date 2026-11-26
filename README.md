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

## License

Apache-2.0. See [`LICENSE`](LICENSE).

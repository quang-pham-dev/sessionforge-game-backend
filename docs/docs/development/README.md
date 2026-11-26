# Development Guides

This folder is for contributors who build, test, or extend the framework.

## Documents

- `setup.md` — toolchains and local prerequisites.
- `testing.md` — unit, integration, end-to-end, and load-test strategy.
- `game-mode-guide.md` — how to implement a new Rust `GameMode`.
- `contracts.md` — how to change protobuf and generated code safely.
- `debugging.md` — correlation IDs, logs, and common local failures.

All guides must distinguish tests that run without infrastructure from tests
that require Docker services.

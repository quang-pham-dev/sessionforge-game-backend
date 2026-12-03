# Development Guides

This directory is for contributors who build, test, debug, or extend SessionForge.

## Guides

| Document | Focus |
| --- | --- |
| [`setup.md`](setup.md) | Required toolchains, environment variables, and verified local workflows |
| [`testing.md`](testing.md) | Unit, integration, headless E2E, Docker E2E, and benchmark matrix |
| [`game-mode-guide.md`](game-mode-guide.md) | Step-by-step guide to implementing and registering a deterministic Rust `GameMode` |
| [`contracts.md`](contracts.md) | Safely editing Protobuf definitions, regenerating code, and verifying compatibility |
| [`debugging.md`](debugging.md) | Correlation IDs, readiness/metrics inspection, and diagnosing local failures |

All guides explicitly distinguish checks that run offline without external infrastructure from checks that require Docker Compose (PostgreSQL, Redis, and Kafka).

# Operations Documentation

This folder describes how to observe and operate a deployed system.

## Documents

- `health-and-readiness.md` — endpoint semantics and dependency checks.
- `observability.md` — logs, metrics, traces, and correlation identifiers.
- `capacity.md` — room capacity, Kafka partitions, Redis TTLs, and baseline methodology.
- `deployment.md` — local, single-host, and future multi-node deployment boundaries.
- `security.md` — secrets, token handling, network exposure, and threat assumptions.

Operational claims must include the environment and measurement method. The
project must not present a local benchmark as a universal production guarantee.

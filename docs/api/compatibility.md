# Compatibility and Versioning

**Status:** Accepted & Enforced in CI

SessionForge enforces contract-first evolution across REST, gRPC, WebSocket, and Kafka boundaries so Go and Rust services can deploy and roll back safely.

## Versioning Policy

| Surface | Versioning Mechanism | Breaking Change Rule |
| --- | --- | --- |
| **REST API** | URL major prefix (`/api/v1`) | Add `/api/v2` for incompatible request/response changes; keep `/api/v1` during deprecation window |
| **Protobuf / gRPC** | Package namespace (`sessionforge.<domain>.v1`) | Prefer additive fields; never reuse field numbers or change field semantics in-place |
| **WebSocket** | Handshake `protocol_version` (`1`) | Reject unknown versions with `unsupported_protocol`; increment version for incompatible frame changes |
| **Kafka Events** | Topic suffix (`.v1`) + `EventEnvelope.schema_version` | Additive optional fields stay in `v1`; incompatible payloads require a new topic family (`.v2`) and consumer rollout plan |
| **GameMode Runtime** | `(mode_id, version)` pair in `ModeRegistry` | Increment mode version for any deterministic simulation change; never silently upgrade historical replays |

## Enforcement Rules

- **Never edit generated files** under `internal/go/contracts/` or `crates/contracts/`; modify `.proto` files under `contracts/proto/` and regenerate.
- **Automated CI checks** (`.github/workflows/ci.yml` → `contracts` job) run:
  - `./scripts/check-generated.sh` — verifies committed Go generated stubs match `buf generate`.
  - `./contracts/verify-contracts.sh` — runs `buf lint` and schema validation.
- **Expand/contract database migrations:** Schema changes must stay compatible with the previous service binary during rollouts so application rollback remains safe ([`docs/operations/disaster-recovery.md`](../operations/disaster-recovery.md)).

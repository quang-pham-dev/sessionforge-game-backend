# Changing Contracts

**Status:** Implemented

Versioned Protobuf definitions under [`contracts/proto/`](../../contracts/proto/) are the single source of truth for internal gRPC services and Kafka domain events. Generated Go bindings live in [`internal/go/contracts/`](../../internal/go/contracts/) and Rust bindings compile via [`crates/contracts/build.rs`](../../crates/contracts/build.rs).

## Safe Change Workflow

1. **Edit the `.proto` file** under `contracts/proto/sessionforge/<domain>/v1/`.
   - Prefer additive fields with new field numbers.
   - Never reuse removed field numbers or change the semantic meaning of existing fields.
   - For breaking changes, introduce a new versioned package (`v2`) along with a migration and consumer rollout plan (see [`docs/api/compatibility.md`](../api/compatibility.md)).
2. **Regenerate Go bindings** using Buf (`contracts/buf.gen.yaml`):
   ```bash
   (cd contracts && buf generate)
   ```
3. **Verify lint and generation reproducibility** (exact checks executed by CI):
   ```bash
   ./scripts/check-generated.sh
   ./contracts/verify-contracts.sh
   ```
4. **Run cross-language tests:**
   ```bash
   make test
   ```
5. **Update API documentation** under [`docs/api/`](../api/README.md) (`rpc.md`, `events.md`, `rest.md`, or `realtime.md`) in the same commit/PR.

## Rules

- **Never hand-edit generated files** under `internal/go/contracts/`.
- Pin Buf (`1.50.0`), `protoc-gen-go` (`v1.36.10`), and `protoc-gen-go-grpc` (`v1.5.1`) to match [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) so generated output remains deterministic across contributors.

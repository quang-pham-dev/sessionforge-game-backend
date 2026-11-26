# Development Setup

The repository targets Go 1.26+, a stable Rust toolchain, Docker, Docker
Compose, and protobuf generation tooling. Exact versions are pinned by the
repository manifests and CI once implementation starts.

The supported first workflow is:

```text
make infra-up
make generate
make test
make run-headless
make infra-down
```

The command names are part of the contributor interface and must remain
documented if they change.

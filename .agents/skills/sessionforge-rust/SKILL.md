---
name: sessionforge-rust
description: Use when implementing Rust matchmaking, realtime sessions, WebSocket transport, async coordination, or shared runtime crates in SessionForge.
---

# SessionForge Rust Practices

- Keep active room state owned by one deterministic room loop.
- Network tasks decode, authenticate, rate-limit, and enqueue commands; they do not mutate game state.
- Keep transport code separate from `GameMode` rules and domain state.
- Bound outbound queues and isolate slow clients from the tick loop.
- Use explicit IDs, sequence numbers, server ticks, and protocol versions.
- Make reconnect and duplicate commands safe by design and test them directly.
- Avoid blocking operations in async tasks; isolate database, Redis, and Kafka adapters.
- Run `cargo fmt --check`, `cargo clippy --all-targets --all-features -- -D warnings`, and `cargo test` before handoff.
- Do not trust player IDs, positions, damage, rewards, or terminal results from clients.

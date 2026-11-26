# Adding a GameMode

Implement a new Rust `GameMode` when a game needs different simulation rules,
not when it only needs different configuration.

1. Define the minimal commands and authoritative state.
2. Implement initialization, command validation, tick advancement, snapshot,
   and terminal-result methods.
3. Keep the adapter independent of Kafka, PostgreSQL, Redis, and WebSocket.
4. Add deterministic tests for valid, invalid, duplicate, and terminal commands.
5. Add a protocol example and update the glossary if the new mode introduces a term.
6. Add an ADR only if the mode changes a shared runtime boundary or contract.

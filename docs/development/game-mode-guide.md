# Adding a GameMode

Implement a new Rust `GameMode` when a game needs different simulation rules,
not when it only needs different configuration.

## Runtime boundary

The shared `sessionforge-game-runtime` crate owns only deterministic
simulation contracts:

- `GameMode` defines command application, ticking, snapshots, and terminal
  results.
- `ModeMetadata` identifies a mode and version and declares player and tick
  limits.
- `RegisteredMode` provides metadata and a configuration-aware factory.
- `ModeRegistry` resolves an exact `(mode_id, version)` pair and rejects
  unknown or incompatible versions.
- `ReplayLog` stores ordered opaque command records and computes a stable
  state hash from mode metadata and records.

The registry does not know Kafka, PostgreSQL, Redis, or WebSocket types. Session
infrastructure can resolve a mode and then pass authoritative commands to the
selected mode without importing gameplay rules.

## Steps

1. Define the minimal commands, configuration, and authoritative state.
2. Implement `GameMode` initialization, command validation, tick advancement,
   snapshot, and terminal-result methods.
3. Implement `RegisteredMode` metadata and a configuration-aware factory.
4. Register the mode with `ModeRegistry` and choose an explicit version for
   any incompatible behavior change.
5. Add deterministic tests for valid, invalid, duplicate, terminal, and replay
   cases. Use the same seed and command sequence to compare snapshots/results.
6. Keep the adapter independent of infrastructure and add protocol mapping in
   session only when clients need the new command or snapshot fields.
7. Add a protocol example and update the glossary if the new mode introduces a
   term.
8. Add an ADR only if the mode changes a shared runtime boundary or contract.

## Dungeon example

`sessionforge-dungeon-mode` keeps `DungeonMode::new` as the compatibility
constructor for the original two-player flow. New behavior uses
`DungeonConfig` and `DungeonMode::new_with_config`, which supports multiple
enemies, player health/death, party wipe, attack cooldowns, and deterministic
seeded loot. `EnemyAttack` is server-side simulation input and is intentionally
not exposed through the client command protocol.

## Replay format

Persist or transmit a replay as:

```text
mode_id, version, seed, [(sequence, command_bytes)...]
```

Records must be ordered by authoritative sequence. Replaying the same mode
version, seed, and records must produce the same snapshot/result and
`ReplayLog::state_hash()`. A mode version is not silently upgraded during
replay; resolve the exact version through `ModeRegistry` first.

# Glossary

- **Authoritative server:** the server that validates inputs and decides the
  canonical game outcome.
- **Command:** a client request expressing intent, such as moving or attacking.
- **GameMode:** a Rust implementation of game-specific rules used by the session runtime.
- **Room:** an isolated multiplayer session with a bounded player membership.
- **Session:** the running server-side process/state for one room.
- **Snapshot:** a serialized view of authoritative state at a server tick.
- **Terminal result:** the durable outcome emitted when a room finishes or fails.
- **Match ticket:** an idempotent request to join matchmaking.
- **Platform service:** a Go service that owns durable identity or business state.
- **Realtime plane:** Rust matchmaking and session services responsible for active play.

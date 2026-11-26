# Service Boundaries

| Service | Language | Owns | Must not own |
|---|---|---|---|
| Gateway | Go | Public REST, auth middleware, request routing | Game rules or room state |
| Identity | Go | Accounts, credentials, token claims | Inventory or match state |
| Player/Progression | Go | Profile, XP, durable dungeon results | Active room state |
| Economy/Inventory | Go | Currency, rewards, item ownership | Client-provided outcomes |
| Matchmaking | Rust | Tickets, queue assignment, room allocation | Durable rewards |
| Game Session | Rust | Room lifecycle, tick loop, commands, snapshots | Cross-service business tables |
| GameMode | Rust crate | Game-specific simulation rules | Direct platform database access |
| Headless client | Rust | Protocol example and test scenarios | Authoritative decisions |

## Dependency rules

1. Public clients call the gateway for platform APIs and the session endpoint
   for realtime traffic.
2. Services call each other through versioned RPC or events, never through
   another service's tables.
3. The session service publishes terminal results; it does not directly grant
   currency or items.
4. The `GameMode` returns domain results to the runtime; it does not know Kafka,
   PostgreSQL, Redis, or WebSocket.

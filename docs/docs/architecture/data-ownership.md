# Data Ownership

| Data | Owner | Store | Lifetime |
|---|---|---|---|
| Account and credentials | Identity | PostgreSQL | Durable |
| Player profile and XP | Progression | PostgreSQL | Durable |
| Currency and inventory | Economy/Inventory | PostgreSQL | Durable |
| Match tickets and presence | Matchmaking | Redis | TTL-bound |
| Room lookup/reconnect metadata | Session/Matchmaking | Redis | TTL-bound |
| Active room simulation | Session | Rust memory | Session lifetime |
| Terminal result and reward event | Event/Progression | Kafka + PostgreSQL | Durable |

No service owns a read model by silently copying another service's tables. A
read model must be built from an explicit event contract and have a documented
freshness and recovery policy.

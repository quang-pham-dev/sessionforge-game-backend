# API and Protocol Documentation

**Status:** Implemented (v1 contract surface)

This directory documents all public and internal contracts across SessionForge clients, Go platform services, Rust realtime services, and Kafka event consumers. Versioned Protobuf definitions under [`contracts/proto/`](../../contracts/proto/) are the canonical source of truth; generated Go and Rust code is never edited manually.

## Contract Surfaces

| Surface | Transport / Format | Primary Owner | Document |
| --- | --- | --- | --- |
| Public Platform API | HTTP / JSON (`/api/v1`) | Go Gateway (`:8080`) | [`rest.md`](rest.md) |
| Internal Service RPC | gRPC / Protobuf (`v1`) | Identity (`:7001`), Matchmaking (`:7002`), Session (`:7003`) | [`rpc.md`](rpc.md) |
| Realtime Session Protocol | WebSocket / Tagged JSON (`protocol_version: 1`) | Rust Session (`:9000`) | [`realtime.md`](realtime.md) |
| Durable Domain Events | Kafka / Protobuf (`v1`) | Session producer → Progression & Economy consumers | [`events.md`](events.md) |
| Versioning & Evolution | Buf lint, SemVer, additive rules | All services | [`compatibility.md`](compatibility.md) |

## Contract Rules

- Every contract specifies explicit version fields, stable error codes or HTTP status mappings, and state ownership.
- Clients never supply authoritative player IDs, positions, damage, rewards, or match outcomes; identity is derived from validated bearer tokens.
- Verify contract hygiene and generated output reproducibility with [`contracts/verify-contracts.sh`](../../contracts/verify-contracts.sh) and [`scripts/check-generated.sh`](../../scripts/check-generated.sh).

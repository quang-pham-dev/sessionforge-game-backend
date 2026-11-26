# Event-Driven Model

Kafka carries durable domain events, not realtime transport messages.

## Event requirements

Every event contains:

- Event ID.
- Event type and schema version.
- Aggregate/room ID where applicable.
- Player ID where applicable.
- Occurred-at timestamp.
- Producer/service identity.
- Payload defined by versioned protobuf.

## Delivery semantics

Consumers must assume at-least-once delivery. A consumer records the event ID
within the same transaction as its durable side effect when possible. Failed
messages use bounded retries and a dead-letter topic with operator visibility.

## Initial event families

- `player.lifecycle.v1`
- `dungeon.started.v1`
- `dungeon.completed.v1`
- `dungeon.failed.v1`
- `reward.applied.v1`

Topic partition keys must preserve ordering for the aggregate whose state is
being changed; the implementation plan must define the exact key per topic.

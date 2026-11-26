# Kafka Events

Events are versioned protobuf messages. The event envelope contains event ID,
type, version, producer, aggregate ID, and occurred-at timestamp.

## Consumer rules

1. Validate envelope and payload before business processing.
2. Deduplicate by event ID.
3. Apply database side effects transactionally.
4. Commit the Kafka offset only after the side effect is durable.
5. Route permanently invalid messages to a dead-letter topic.

The first implementation must document topic names, partition keys, retention,
consumer groups, retry limits, and dead-letter handling before enabling the
corresponding consumer in the end-to-end stack.

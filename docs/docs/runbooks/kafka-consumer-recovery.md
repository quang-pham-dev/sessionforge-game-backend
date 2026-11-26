# Runbook: Kafka Consumer Recovery

1. Record topic, partition, consumer group, event ID, and error code.
2. Check lag and whether the message is retryable.
3. Verify the idempotency record before replaying a terminal event.
4. Fix the consumer or data issue.
5. Replay through the documented retry/dead-letter mechanism.
6. Confirm PostgreSQL side effects and consumer lag after recovery.

Never manually grant rewards without recording the corresponding event ID and
operator action.

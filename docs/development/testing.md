# Testing Strategy

- **Unit tests:** deterministic domain rules, validation, token claims, and
  idempotency; no external services.
- **Component tests:** one service with fakes for Redis, Kafka, or repositories.
- **Integration tests:** real PostgreSQL, Redis, and Kafka in Docker.
- **End-to-end tests:** headless clients authenticate, match, play, reconnect,
  and verify rewards.
- **Load tests:** measure room/session behavior with environment and scenario
  details recorded beside the result.

Tests must distinguish infrastructure failures from product failures. A test
that cannot start its dependency must fail readiness rather than silently skip.

# Compatibility and Versioning

- REST paths use explicit major versions such as `/api/v1`.
- Protobuf packages use versioned namespaces such as `session.v1`.
- Additive protobuf fields are preferred for compatible changes.
- Removing or changing field meaning requires a new version.
- WebSocket envelopes carry a protocol version during handshake.
- Kafka events retain their schema version in the envelope and topic family.
- Generated code is never edited manually.

# Deployment Boundaries

The MVP supports local Docker Compose first. A future single-host deployment
may run Go services, Rust services, PostgreSQL, Redis, and Kafka separately.

Production deployment is not considered supported until the project documents
secret injection, TLS, service discovery, persistence backups, Kafka retention,
room placement, and failure recovery. Cloud-provider-specific instructions
belong in separate documents and must not leak provider credentials.

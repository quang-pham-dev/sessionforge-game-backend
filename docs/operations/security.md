# Security Baseline

- Validate and authorize every client command on the server.
- Never trust a client-supplied player ID, result, reward, position, or damage value.
- Store only password hashes and keep secrets in environment/secret managers.
- Use TLS for non-local deployments.
- Scope service credentials to the minimum required topics/tables.
- Apply message-size, rate, and connection limits.
- Avoid logging tokens, passwords, raw credentials, or sensitive personal data.
- Treat Kafka events as untrusted input at every consumer boundary.

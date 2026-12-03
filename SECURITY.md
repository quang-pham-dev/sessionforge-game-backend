# Security Policy

## Reporting a vulnerability

Do not open a public issue for a vulnerability. Contact the maintainers using
the security contact configured on the GitHub repository and include a clear
reproduction, affected commit, impact, and a suggested mitigation if known.

## Development security rules

- Never commit `.env` files, credentials, JWT secrets, or production data.
- Keep JWT signing secrets in environment configuration and use at least 32
  bytes of entropy.
- Validate all client commands on the authoritative session loop.
- Use parameterized SQL and apply processed-event deduplication in the same
  transaction as progression and reward updates.
- Treat reconnect tokens as bearer credentials and rotate or expire them in a
  production adapter.
- Keep public error responses generic and put diagnostic detail in protected
  structured logs.
- Treat client input and Kafka payloads as untrusted, keep server authority for
  positions, damage, rewards, and outcomes, and use TLS with scoped credentials
  outside local development.
- Identity owns JWT validation and revocation. Do not add direct Gateway reads
  of Identity tables; use the internal Identity gRPC boundary.
- Access tokens are short-lived and contain a unique `jti`. Logout revokes the
  token in PostgreSQL, while expired revocations are no longer considered
  active.
- Refresh-token and signing-key rotation are not yet production features and
  must not be implied by the current access-token flow.

## Release security

- CI runs Go vulnerability, filesystem, secret, and Cargo license/advisory
  scans.
- Release images are published only from semantic-version tags and include
  BuildKit provenance and SBOM attestations.
- Production deployments must pin an immutable image version and inject
  secrets through the platform secret manager.

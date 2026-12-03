# Security Policy

## Supported Versions

SessionForge is currently in active pre-`1.0` development. Security fixes are applied to the `main` branch and the latest tagged release.

| Version / Branch | Supported |
| --- | --- |
| `main` | Yes |
| Latest `v0.x` tag | Yes |
| Older tags | No (upgrade to latest) |

## Reporting a Vulnerability

**Do not open a public GitHub issue for a security vulnerability.**

Please report vulnerabilities privately using **GitHub Private Vulnerability Reporting**:

- Open a private advisory at [Security Advisories](https://github.com/quang-pham-dev/sessionforge-game-backend/security/advisories/new).

Include as much of the following as possible:

- Affected component(s), commit SHA, or release tag
- Clear reproduction steps or proof-of-concept
- Potential impact and trust boundary affected
- Suggested mitigation or patch (if known)

### Response Expectations

- **Acknowledgement:** within 3 business days
- **Triage & severity assessment:** within 7 business days
- **Coordinated disclosure:** maintainers will coordinate fix verification and release notes before public disclosure

## Development Security Rules

- Never commit `.env` files, credentials, JWT secrets, or production data.
- Keep JWT signing secrets in environment configuration or a secret manager and use at least **32 bytes** of entropy (`SESSIONFORGE_JWT_SECRET`).
- Validate and authorize all client commands on the authoritative Rust session loop.
- Use parameterized SQL and record `processed_game_events` deduplication in the same PostgreSQL transaction as progression and reward updates.
- Treat reconnect tokens as bearer credentials and rotate or expire them in a production adapter.
- Keep public HTTP and WebSocket error responses generic; place diagnostic details in protected structured logs without logging tokens, passwords, or raw `Authorization` headers.
- Treat client input and Kafka payloads as untrusted at every boundary; enforce server authority for positions, damage, rewards, and outcomes; use TLS with scoped credentials outside local development.
- Identity owns JWT validation and revocation. Do not add direct Gateway reads of Identity tables; use the internal Identity gRPC boundary (`ValidateToken`, `RevokeToken`).
- Access tokens are short-lived HS256 JWTs containing a unique `jti`. Logout revokes the token in PostgreSQL (`003_auth_revocations.sql`), while expired revocations are no longer considered active.
- Refresh-token and signing-key rotation are planned follow-ups and must not be implied by the current access-token flow.

## Release & Supply-Chain Security

- CI runs Go vulnerability scanning (`govulncheck`), filesystem vulnerability scanning (Trivy), secret scanning (Gitleaks), and Rust license/advisory checks (`cargo-deny`).
- Release container images are scanned with Trivy (`CRITICAL,HIGH`) prior to push, published only from semantic-version tags (`v*`), and include BuildKit provenance (`mode=max`) and SBOM attestations.
- Production deployments must pin an immutable image version or digest and inject secrets through the platform secret manager (see [`deployments/production/README.md`](deployments/production/README.md)).

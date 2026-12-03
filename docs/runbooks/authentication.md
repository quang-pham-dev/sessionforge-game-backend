# Authentication Runbook

## Current policy

- Access tokens are signed JWTs using HS256.
- The signing secret must contain at least 32 bytes and is supplied through
  `SESSIONFORGE_JWT_SECRET`.
- Tokens include issuer, audience, issued-at, expiry, subject, role, and a
  unique token ID (`jti`).
- Identity owns token validation and revocation through the internal gRPC
  `ValidateToken` and `RevokeToken` methods.
- Production revocations are stored in PostgreSQL and expire with the token.
- `POST /api/v1/auth/logout` revokes the presented access token.
- Register and login are rate-limited per client address. Request bodies are
  bounded and unknown JSON fields are rejected.
- Authentication errors are intentionally generic to avoid account or token
  state disclosure.

## Operational checks

1. Confirm `SESSIONFORGE_JWT_SECRET` is configured and is not a development
   placeholder.
2. Confirm `IDENTITY_STORAGE=postgres` in production-like environments.
3. Confirm migration `003_auth_revocations.sql` is applied.
4. If Identity cannot reach PostgreSQL, token validation fails closed and the
   Gateway rejects authenticated requests with the generic `401
   authentication required` response. Monitor the dependency error metric and
   service readiness separately when diagnosing an Identity outage.
5. Never log access tokens, passwords, or full Authorization headers.

## Token rotation

The current MVP exposes short-lived access tokens and logout revocation. A
refresh-token and signing-key rotation protocol remains a planned follow-up;
it must define refresh-token storage, rotation reuse detection, key IDs, and
overlap windows before production rollout.

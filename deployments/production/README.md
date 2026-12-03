# Production reference deployment

This directory is a provider-neutral reference, not a turnkey production
deployment. It assumes PostgreSQL, Redis, and Kafka are supplied as managed or
separately operated dependencies.

Before starting, inject `SESSIONFORGE_IMAGE_PREFIX`, `SESSIONFORGE_VERSION`,
`DATABASE_URL`, `REDIS_URL`, `KAFKA_BROKERS`, `SESSION_PUBLIC_ENDPOINT`, and a
32-byte-or-longer `SESSIONFORGE_JWT_SECRET` through the deployment secret
manager. Do not put those values in a committed `.env` file.

Validate without printing interpolated secrets:

```bash
docker compose -f deployments/production/compose.reference.yml config --quiet
docker compose -f deployments/production/compose.reference.yml up -d
```

Put TLS, external authentication/rate limiting, network policy, resource
limits, autoscaling, and persistent volume policy at the platform boundary.
Use one stable image version for all services during a rollout. The reference
file uses release version tags; production registries should enforce tag
immutability or replace each tag with its published image digest before
deployment. Roll back by restoring the previous image version or digest and
keeping the database migration compatibility window open.

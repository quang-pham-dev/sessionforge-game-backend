# Operations Documentation

This folder describes how to observe, benchmark, secure, deploy, and recover a running SessionForge deployment.

## Documents

| Document | Focus |
| --- | --- |
| [`health-and-readiness.md`](health-and-readiness.md) | Liveness/readiness HTTP contracts and dependency probes across all six services |
| [`observability.md`](observability.md) | Structured JSON logs, provider-neutral `/metrics`, trace context, and graceful shutdown |
| [`capacity.md`](capacity.md) | Capacity planning principles and measurement requirements |
| [`performance-baseline.md`](performance-baseline.md) | Reproducible in-process benchmarks, measured local numbers, and Docker load tests |
| [`deployment.md`](deployment.md) | Local Compose vs. provider-neutral production deployment boundaries |
| [`disaster-recovery.md`](disaster-recovery.md) | Backup scope, restore priorities, Kafka replay safety, and expand/contract rollbacks |
| [`security.md`](security.md) | Server authority, secret handling, transport boundaries, and input trust assumptions |

Operational and performance claims must always include hardware context, workload parameters, and measurement methodology. Local benchmarks are never presented as universal production guarantees.

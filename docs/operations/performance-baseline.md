# Performance Baseline

This document separates measured local results from targets. A result is not
portable until it includes the machine, process limits, room/player counts,
tick rate, snapshot size, network conditions, and test duration.

## Initial benchmark scope

The first benchmark measures the Rust authoritative session loop without
external network or storage dependencies:

- one session process;
- 8 rooms and 2 players per room by default;
- 1,000 move commands per room;
- 50 ms room tick interval;
- command-to-snapshot latency and room tick duration;
- reconnect latency under a repeated reconnect workload;
- p50, p95, and p99 samples.

The local Compose workload caps application services at 1 CPU and 512 MiB
memory. PostgreSQL and Kafka are capped at 1 CPU and 1 GiB; Redis is capped at
0.5 CPU and 256 MiB. These are reproducibility limits, not production sizing
recommendations.

Run it with:

```bash
make bench-session
```

Override the workload when comparing runs:

```bash
SESSIONFORGE_BENCH_ROOMS=32 \
SESSIONFORGE_BENCH_COMMANDS=5000 \
SESSIONFORGE_BENCH_TICK_MS=50 \
make bench-session
```

## Measured results

Initial local run, with hardware context to be captured alongside the next
repeatable run:

```text
rooms=32 commands_per_room=5000 tick_ms=50
command_to_snapshot_ns_p50=25792 command_to_snapshot_ns_p95=67917 command_to_snapshot_ns_p99=165000 samples=160000
room_tick_ns_p50=250 room_tick_ns_p95=5750 room_tick_ns_p99=7167 samples=3200
reconnect_ns_p50=16208 reconnect_ns_p95=29750 reconnect_ns_p99=71375 samples=3200
```

Matchmaking run on the same machine:

```text
rooms=32 players_per_room=4
enqueue_ns_p50=4917 enqueue_ns_p95=7084 enqueue_ns_p99=11208 samples=128
assignment_ns_p50=1750 assignment_ns_p95=2000 assignment_ns_p99=2000 samples=32
```

Hardware context for that run:

- MacBookPro17,1, Apple ARM64 (`T8103`)
- Darwin 24.6.0
- 8 CPU cores
- 16 GiB RAM

These numbers measure the in-process authoritative loop only. They do not
represent WebSocket, gateway, Kafka, Redis, PostgreSQL, CPU, or memory
behavior. Every future result must include the machine, process limits, test
duration, and the exact workload command.

## Networked load and failure coverage

The opt-in Docker load test exercises registration, concurrent matchmaking
enqueue, status polling, and room assignment across multiple rooms:

```bash
SESSIONFORGE_ROOM_LOAD_INTEGRATION=1 \
SESSIONFORGE_ROOM_LOAD_ROOMS=8 \
SESSIONFORGE_AUTH_RATE_LIMIT=32 \
go test ./tests/load -run TestDockerRoomLoad -count=1 -v
```

Pass the same `SESSIONFORGE_AUTH_RATE_LIMIT` value when starting or
recreating the gateway. The default remains 10 authentication attempts per
minute per client IP; the higher value is only for this local multi-player
setup phase.

Existing tests cover slow-client isolation, reconnect and snapshot recovery,
duplicate terminal-event delivery, Redis failure/readiness, Kafka lag/retry
and dead-letter behavior, and PostgreSQL duplicate/rollback behavior. These
are correctness and failure-path checks; they are not yet production-scale
capacity measurements. The next production run should add service-level CPU,
memory, Kafka consumer lag, Redis command latency, and PostgreSQL lock/query
contention samples to the same workload record.

## Initial targets

Targets are provisional and must be revisited after networked Docker and slow
client tests are available:

- command-to-snapshot p95 below 5 ms in the in-process authoritative loop;
- room tick p95 below 1 ms for the default room workload;
- zero command loss under the configured outbound queue capacity;
- no unbounded memory growth during a 10-minute steady-state run.

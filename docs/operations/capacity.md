# Capacity and Performance

**Status:** Accepted methodology (see [`performance-baseline.md`](performance-baseline.md) for measured runs)

## Measurement Discipline

Performance claims must always record:

- CPU, memory, and container resource caps
- Room count, players per room, tick rate, and payload size
- Network topology (in-process vs. Docker loopback vs. multi-host)
- Test duration and exact reproduction command

## Methodology

1. Establish reproducible in-process baselines for the Rust authoritative room loop (`make bench-session`) and matchmaking queue (`make bench-matchmaking`).
2. Validate multi-service networked flows under realistic rate limits and resource caps using the Docker load profile (`tests/load/room_load_test.go`).
3. Profile real bottlenecks before tuning Kafka partitions, PostgreSQL connection pools, Redis TTLs, or introducing multi-node session placement.

See [`performance-baseline.md`](performance-baseline.md) for current local measurements, container limits, and provisional latency targets.

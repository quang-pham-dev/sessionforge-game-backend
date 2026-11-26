# Capacity and Performance

Performance claims must include CPU, memory, room count, player count, tick
rate, payload size, network conditions, and test duration.

The first baseline should measure one Rust session process with multiple rooms,
one Go gateway, local PostgreSQL/Redis/Kafka, and headless clients. Optimize
after profiling; do not select infrastructure based only on theoretical peak
throughput.

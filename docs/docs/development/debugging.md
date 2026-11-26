# Debugging Guide

Start with the request ID, player ID, room ID, event ID, and service name. Trace
the flow from gateway request to matchmaking ticket, session room, terminal
event, and durable reward application.

If a dependency is unavailable, check the corresponding readiness endpoint and
the runbook before changing application code. Never use production secrets in a
local reproduction.

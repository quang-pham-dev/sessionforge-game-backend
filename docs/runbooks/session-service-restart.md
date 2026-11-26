# Runbook: Session Service Restart

The MVP keeps active room state in memory. A process restart therefore affects
active rooms and must be treated as a session availability event.

1. Stop admitting new rooms.
2. Report affected room IDs and player membership.
3. Allow terminal rooms to publish results when possible.
4. Restart and verify readiness.
5. Confirm matchmaking does not return the old session endpoint.
6. Run the reconnect/failure integration scenario.

Cross-node room recovery is not an MVP guarantee and must not be advertised as
one until durable snapshots and placement recovery are implemented.

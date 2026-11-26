# Runtime Flows

## Authentication

1. Client registers or logs in through the Go gateway.
2. Identity returns an access token with player identity and expiry.
3. Gateway validates the token for protected platform requests.
4. Matchmaking and session services validate the identity passed through their
   internal authenticated contract; a query-string player ID is never trusted.

## Matchmaking and room creation

1. Client submits an idempotent match ticket.
2. Matchmaking stores the ticket with a TTL in Redis.
3. The matcher selects two to four compatible tickets.
4. Matchmaking atomically marks tickets assigned and creates a room assignment.
5. Clients receive room ID, session endpoint, and reconnect metadata.

## Room execution

1. Clients connect to the Rust session service over WebSocket.
2. The session authenticates the connection and joins the room.
3. The tick loop consumes validated commands in sequence order.
4. `GameMode` advances deterministic state and produces snapshots/events.
5. The session broadcasts results and isolates slow connections.

## Completion and reward

1. `GameMode` reaches a terminal state.
2. The session writes/publishes one terminal event with a stable event ID.
3. Go consumers record the event ID and apply rewards in one transaction.
4. Duplicate delivery is acknowledged without duplicate application.

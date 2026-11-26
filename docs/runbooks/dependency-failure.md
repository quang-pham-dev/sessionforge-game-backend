# Runbook: Dependency Failure

1. Identify the failed readiness dependency.
2. Inspect Compose status and service logs.
3. Confirm the configured host, port, credentials, and network are development values.
4. Restart only the failed dependency when safe.
5. Re-run readiness before restarting application services.
6. If Kafka was unavailable, inspect consumer retry/dead-letter behavior before
   replaying any event.

Do not delete volumes or reset data as a first response. Destructive cleanup
requires explicit scope and a backup/recovery decision.

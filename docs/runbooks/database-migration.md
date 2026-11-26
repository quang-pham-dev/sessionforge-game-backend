# Runbook: Database Migration

1. Review the migration and its ownership boundary.
2. Run it against a disposable local database first.
3. Verify indexes, constraints, and rollback/forward-recovery behavior.
4. Start the owning service and run its repository/integration tests.
5. Record the migration version and verification result.

Migrations must be forward-only in shared environments unless a rollback is
explicitly designed and tested.

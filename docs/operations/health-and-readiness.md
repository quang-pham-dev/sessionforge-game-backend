# Health and Readiness

- **Liveness:** the process is running and its event loop can respond.
- **Readiness:** required dependencies and contracts are available for the
  service's declared responsibilities.
- **Degraded:** optional consumers or analytics may be unavailable without
  making the core session path ready; this must be explicit.

Readiness responses must identify a stable dependency code without exposing
credentials or internal secrets.

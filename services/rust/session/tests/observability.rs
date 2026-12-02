use std::sync::Arc;

use sessionforge_session::observability::{ServiceMetrics, TraceContext};

#[test]
fn metrics_capture_runtime_boundaries() {
    let metrics = ServiceMetrics::default();
    metrics.inc_command_rejections();
    metrics.inc_reconnects();
    metrics.observe_room_tick(42);
    metrics.set_queue_depth(3);
    metrics.observe_event_lag(7);
    metrics.inc_dependency_errors();

    assert_eq!(
        metrics.snapshot(),
        sessionforge_session::observability::MetricsSnapshot {
            command_rejections: 1,
            room_tick_duration_nanos: 42,
            queue_depth: 3,
            reconnects: 1,
            event_lag_millis: 7,
            dependency_errors: 1,
        }
    );
}

#[test]
fn trace_context_preserves_boundary_identifiers() {
    let context = TraceContext::from_headers(
        Some("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"),
        Some("v1"),
    );
    assert_eq!(
        context.trace_id.as_deref(),
        Some("4bf92f3577b34da6a3ce929d0e0e4736")
    );
    assert_eq!(context.span_id.as_deref(), Some("00f067aa0ba902b7"));
    assert_eq!(context.protocol_version.as_deref(), Some("v1"));
    let _ = Arc::new(context);
}

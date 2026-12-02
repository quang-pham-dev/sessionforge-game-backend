use std::sync::atomic::{AtomicI64, Ordering};

#[derive(Debug, Default)]
pub struct ServiceMetrics {
    command_rejections: AtomicI64,
    room_tick_duration_nanos: AtomicI64,
    queue_depth: AtomicI64,
    reconnects: AtomicI64,
    event_lag_millis: AtomicI64,
    dependency_errors: AtomicI64,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct MetricsSnapshot {
    pub command_rejections: i64,
    pub room_tick_duration_nanos: i64,
    pub queue_depth: i64,
    pub reconnects: i64,
    pub event_lag_millis: i64,
    pub dependency_errors: i64,
}

impl ServiceMetrics {
    pub fn inc_command_rejections(&self) {
        self.command_rejections.fetch_add(1, Ordering::Relaxed);
    }

    pub fn observe_room_tick(&self, duration_nanos: u128) {
        self.room_tick_duration_nanos.fetch_add(
            duration_nanos.min(i64::MAX as u128) as i64,
            Ordering::Relaxed,
        );
    }

    pub fn set_queue_depth(&self, depth: usize) {
        self.queue_depth
            .store(depth.min(i64::MAX as usize) as i64, Ordering::Relaxed);
    }

    pub fn inc_reconnects(&self) {
        self.reconnects.fetch_add(1, Ordering::Relaxed);
    }

    pub fn observe_event_lag(&self, millis: u64) {
        self.event_lag_millis
            .store(millis.min(i64::MAX as u64) as i64, Ordering::Relaxed);
    }

    pub fn inc_dependency_errors(&self) {
        self.dependency_errors.fetch_add(1, Ordering::Relaxed);
    }

    pub fn snapshot(&self) -> MetricsSnapshot {
        MetricsSnapshot {
            command_rejections: self.command_rejections.load(Ordering::Relaxed),
            room_tick_duration_nanos: self.room_tick_duration_nanos.load(Ordering::Relaxed),
            queue_depth: self.queue_depth.load(Ordering::Relaxed),
            reconnects: self.reconnects.load(Ordering::Relaxed),
            event_lag_millis: self.event_lag_millis.load(Ordering::Relaxed),
            dependency_errors: self.dependency_errors.load(Ordering::Relaxed),
        }
    }
}

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct TraceContext {
    pub trace_id: Option<String>,
    pub span_id: Option<String>,
    pub protocol_version: Option<String>,
}

impl TraceContext {
    pub fn from_headers(traceparent: Option<&str>, protocol_version: Option<&str>) -> Self {
        Self {
            trace_id: traceparent
                .and_then(|value| value.split('-').nth(1))
                .map(str::to_owned),
            span_id: traceparent
                .and_then(|value| value.split('-').nth(2))
                .map(str::to_owned),
            protocol_version: protocol_version.map(str::to_owned),
        }
    }
}

use std::sync::atomic::{AtomicI64, Ordering};

#[derive(Debug, Default)]
pub struct ServiceMetrics {
    queue_depth: AtomicI64,
    assignment_latency_millis: AtomicI64,
    dependency_errors: AtomicI64,
}

impl ServiceMetrics {
    pub fn set_queue_depth(&self, depth: usize) {
        self.queue_depth
            .store(depth.min(i64::MAX as usize) as i64, Ordering::Relaxed);
    }

    pub fn observe_assignment_latency(&self, millis: u64) {
        self.assignment_latency_millis
            .store(millis.min(i64::MAX as u64) as i64, Ordering::Relaxed);
    }

    pub fn inc_dependency_errors(&self) {
        self.dependency_errors.fetch_add(1, Ordering::Relaxed);
    }

    pub fn snapshot(&self) -> (i64, i64, i64) {
        (
            self.queue_depth.load(Ordering::Relaxed),
            self.assignment_latency_millis.load(Ordering::Relaxed),
            self.dependency_errors.load(Ordering::Relaxed),
        )
    }
}

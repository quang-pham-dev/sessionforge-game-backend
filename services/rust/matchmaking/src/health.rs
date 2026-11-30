#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct HealthStatus {
    pub redis: bool,
}

pub fn check<S: crate::RedisStore>(store: &S) -> HealthStatus {
    HealthStatus {
        redis: store.ping().is_ok(),
    }
}

impl HealthStatus {
    pub fn live() -> Self {
        Self { redis: true }
    }
    pub fn readiness(self) -> bool {
        self.redis
    }
}

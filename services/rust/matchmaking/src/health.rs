#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct HealthStatus {
    pub redis: bool,
}

impl HealthStatus {
    pub fn live() -> Self {
        Self { redis: true }
    }
    pub fn readiness(self) -> bool {
        self.redis
    }
}

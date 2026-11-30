#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct HealthStatus {
    pub ready: bool,
    pub postgres: bool,
    pub redis: bool,
    pub kafka: bool,
}

impl HealthStatus {
    pub fn live() -> Self {
        Self {
            ready: true,
            postgres: true,
            redis: true,
            kafka: true,
        }
    }
    pub fn readiness(self) -> bool {
        self.ready && self.postgres && self.redis && self.kafka
    }

    pub fn endpoint(self, path: &str) -> (u16, &'static str) {
        match path {
            "/health/live" => (200, "ok"),
            "/health/ready" if self.readiness() => (200, "ready"),
            "/health/ready" => (503, "dependencies unavailable"),
            _ => (404, "not found"),
        }
    }
}

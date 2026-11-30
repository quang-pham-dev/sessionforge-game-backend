use sessionforge_session::health::HealthStatus;

#[test]
fn health_and_readiness_fail_closed_when_a_dependency_is_down() {
    let healthy = HealthStatus::live();
    assert_eq!(healthy.endpoint("/health/live"), (200, "ok"));
    assert_eq!(healthy.endpoint("/health/ready"), (200, "ready"));

    let unhealthy = HealthStatus {
        redis: false,
        ..healthy
    };
    assert_eq!(unhealthy.endpoint("/health/live"), (200, "ok"));
    assert_eq!(
        unhealthy.endpoint("/health/ready"),
        (503, "dependencies unavailable")
    );
}

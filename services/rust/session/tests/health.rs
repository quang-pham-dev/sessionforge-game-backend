use sessionforge_session::health::HealthStatus;
use tokio::{
    io::{AsyncReadExt, AsyncWriteExt},
    net::TcpListener,
    sync::oneshot,
    time::{timeout, Duration},
};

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

#[tokio::test]
async fn health_server_drains_and_stops_on_shutdown_signal() {
    let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
    let address = listener.local_addr().unwrap();
    let (shutdown_sender, shutdown_receiver) = oneshot::channel();
    let server = tokio::spawn(sessionforge_session::health::serve_http_with_shutdown(
        listener,
        HealthStatus::live,
        async move {
            let _ = shutdown_receiver.await;
        },
    ));

    let mut client = tokio::net::TcpStream::connect(address).await.unwrap();
    client
        .write_all(b"GET /health/ready HTTP/1.1\r\nHost: localhost\r\n\r\n")
        .await
        .unwrap();
    let mut response = Vec::new();
    client.read_to_end(&mut response).await.unwrap();
    assert!(String::from_utf8_lossy(&response).starts_with("HTTP/1.1 200 OK"));

    shutdown_sender.send(()).unwrap();
    timeout(Duration::from_secs(1), server)
        .await
        .unwrap()
        .unwrap();
}

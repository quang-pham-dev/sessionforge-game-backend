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
use std::future::Future;
use std::sync::Arc;

use tokio::{
    io::{AsyncReadExt, AsyncWriteExt},
    net::TcpListener,
};

pub async fn serve_http<F>(listener: TcpListener, status: F)
where
    F: Fn() -> HealthStatus + Send + Sync + 'static,
{
    serve_http_with_shutdown(listener, status, std::future::pending()).await;
}

pub async fn serve_http_with_shutdown<F, Shutdown>(
    listener: TcpListener,
    status: F,
    shutdown: Shutdown,
) where
    F: Fn() -> HealthStatus + Send + Sync + 'static,
    Shutdown: Future<Output = ()> + Send + 'static,
{
    serve_http_with_metrics(listener, status, || "{}".to_owned(), shutdown).await;
}

pub async fn serve_http_with_metrics<F, Metrics, Shutdown>(
    listener: TcpListener,
    status: F,
    metrics: Metrics,
    shutdown: Shutdown,
) where
    F: Fn() -> HealthStatus + Send + Sync + 'static,
    Metrics: Fn() -> String + Send + Sync + 'static,
    Shutdown: Future<Output = ()> + Send + 'static,
{
    let status = Arc::new(status);
    let metrics = Arc::new(metrics);
    tokio::pin!(shutdown);
    loop {
        let connection = tokio::select! {
            _ = &mut shutdown => break,
            result = listener.accept() => result,
        };
        let (mut stream, _) = match connection {
            Ok(connection) => connection,
            Err(error) => {
                eprintln!("session health accept failed: {error}");
                continue;
            }
        };
        let status = Arc::clone(&status);
        let metrics = Arc::clone(&metrics);
        tokio::spawn(async move {
            let mut request = [0_u8; 1024];
            let size = match stream.read(&mut request).await {
                Ok(size) => size,
                Err(_) => return,
            };
            let request_text = String::from_utf8_lossy(&request[..size]);
            let path = request_text
                .lines()
                .next()
                .and_then(|line| line.split_whitespace().nth(1))
                .unwrap_or("/");
            let (code, body) = if path == "/metrics" {
                (200, (metrics)())
            } else {
                let (code, body) = status().endpoint(path);
                (code, body.to_owned())
            };
            let reason = match code {
                200 => "OK",
                404 => "Not Found",
                _ => "Service Unavailable",
            };
            let response = format!(
                "HTTP/1.1 {code} {reason}\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
                body.len()
            );
            let _ = stream.write_all(response.as_bytes()).await;
        });
    }
}

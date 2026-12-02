use std::{net::SocketAddr, sync::Arc};

use sessionforge_matchmaking::{
    grpc::MatchmakingGrpcService, redis_store::RedisClient, Matchmaking,
};
use tokio::{net::TcpListener, sync::broadcast};
use tonic::transport::Server;

#[tokio::main]
async fn main() {
    let url = std::env::var("REDIS_URL").unwrap_or_else(|_| "redis://127.0.0.1:6379".into());
    let client = match RedisClient::connect(&url) {
        Ok(client) => client,
        Err(error) => {
            eprintln!("redis connection failed: {}", error.0);
            std::process::exit(1);
        }
    };
    if !sessionforge_matchmaking::health::check(&client).readiness() {
        eprintln!("redis readiness check failed");
        std::process::exit(1);
    }
    let health_client = client.clone();
    let health_address = std::env::var("MATCHMAKING_HTTP_ADDR")
        .unwrap_or_else(|_| "0.0.0.0:8082".into())
        .parse::<SocketAddr>()
        .expect("MATCHMAKING_HTTP_ADDR must be a valid socket address");
    let health_listener = TcpListener::bind(health_address)
        .await
        .expect("MATCHMAKING_HTTP_ADDR must be available");
    let metrics = Arc::new(sessionforge_matchmaking::observability::ServiceMetrics::default());
    let health_metrics = Arc::clone(&metrics);
    let (shutdown_sender, _) = broadcast::channel::<()>(2);
    let mut health_shutdown = shutdown_sender.subscribe();
    let mut grpc_shutdown = shutdown_sender.subscribe();
    tokio::spawn(async move {
        let _ = tokio::signal::ctrl_c().await;
        let _ = shutdown_sender.send(());
    });
    tokio::spawn(async move {
        sessionforge_matchmaking::health::serve_http_with_metrics(
            health_listener,
            move || sessionforge_matchmaking::health::check(&health_client),
            move || {
                let (queue_depth, assignment_latency_millis, dependency_errors) = health_metrics.snapshot();
                format!("{{\"queue_depth\":{queue_depth},\"assignment_latency_millis\":{assignment_latency_millis},\"dependency_errors_total\":{dependency_errors}}}")
            },
            async move {
                let _ = health_shutdown.recv().await;
            },
        )
        .await;
    });
    let service =
        MatchmakingGrpcService::new(Arc::new(Matchmaking::new_with_metrics(client, metrics)))
            .into_server();
    let address = std::env::var("MATCHMAKING_GRPC_ADDR")
        .unwrap_or_else(|_| "0.0.0.0:7002".into())
        .parse()
        .expect("MATCHMAKING_GRPC_ADDR must be a valid socket address");
    println!("SessionForge Rust matchmaking service ready");
    if let Err(error) = Server::builder()
        .add_service(service)
        .serve_with_shutdown(address, async move {
            let _ = grpc_shutdown.recv().await;
        })
        .await
    {
        eprintln!("matchmaking gRPC server failed: {error}");
        std::process::exit(1);
    }
}

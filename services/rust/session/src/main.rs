use std::{net::SocketAddr, sync::Arc};

use sessionforge_session::observability::ServiceMetrics;
use sessionforge_session::{
    config::SessionConfig, connection::RoomActor, events::KafkaEventPublisher,
    grpc::SessionGrpcService, room::Room, server::serve_connection,
};
use tokio::{
    net::TcpListener,
    sync::{broadcast, Mutex},
    task::JoinSet,
    time::timeout,
};
use tonic::transport::Server;

#[tokio::main]
async fn main() {
    let mut config = SessionConfig::from_env();
    if let Some(brokers) = config.kafka_brokers.clone() {
        let (publisher, receiver) = KafkaEventPublisher::new(config.kafka_topic.clone(), 256);
        let publisher = Arc::new(Mutex::new(publisher));
        let topic = config.kafka_topic.clone();
        tokio::spawn(async move {
            if let Err(error) = KafkaEventPublisher::run(receiver, brokers, topic).await {
                eprintln!("session Kafka publisher stopped: {error}");
            }
        });
        config.websocket.terminal_publisher = Some(publisher);
    }
    let listener = match TcpListener::bind(&config.bind_addr).await {
        Ok(listener) => listener,
        Err(error) => {
            eprintln!("session listener failed: {error}");
            std::process::exit(1);
        }
    };
    let health_address = std::env::var("SESSION_HTTP_ADDR")
        .unwrap_or_else(|_| "0.0.0.0:8083".into())
        .parse::<SocketAddr>()
        .expect("SESSION_HTTP_ADDR must be a valid socket address");
    let health_listener = TcpListener::bind(health_address)
        .await
        .expect("SESSION_HTTP_ADDR must be available");
    let metrics = Arc::new(ServiceMetrics::default());
    let (shutdown_sender, _) = broadcast::channel::<()>(2);
    let mut health_shutdown = shutdown_sender.subscribe();
    let mut grpc_shutdown = shutdown_sender.subscribe();
    let mut accept_shutdown = shutdown_sender.subscribe();
    tokio::spawn(async move {
        let _ = tokio::signal::ctrl_c().await;
        let _ = shutdown_sender.send(());
    });
    let health_metrics = Arc::clone(&metrics);
    tokio::spawn(async move {
        sessionforge_session::health::serve_http_with_metrics(
            health_listener,
            sessionforge_session::health::HealthStatus::live,
            move || {
                let snapshot = health_metrics.snapshot();
                format!("{{\"command_rejections_total\":{},\"room_tick_duration_nanos_total\":{},\"queue_depth\":{},\"reconnects_total\":{},\"event_lag_millis\":{},\"dependency_errors_total\":{}}}", snapshot.command_rejections, snapshot.room_tick_duration_nanos, snapshot.queue_depth, snapshot.reconnects, snapshot.event_lag_millis, snapshot.dependency_errors)
            },
            async move {
                let _ = health_shutdown.recv().await;
            },
        )
        .await;
    });
    config.websocket.metrics = Arc::clone(&metrics);
    let actor = Arc::new(RoomActor::spawn_with_metrics(
        Room::empty(config.room_id),
        Arc::clone(&metrics),
    ));
    let grpc_address = config
        .grpc_addr
        .parse()
        .expect("SESSION_GRPC_ADDR must be a valid socket address");
    let grpc_service =
        SessionGrpcService::new(config.public_endpoint.clone(), 4).into_server();
    tokio::spawn(async move {
        if let Err(error) = Server::builder()
            .add_service(grpc_service)
            .serve_with_shutdown(grpc_address, async move {
                let _ = grpc_shutdown.recv().await;
            })
            .await
        {
            eprintln!("session gRPC server failed: {error}");
        }
    });
    println!("SessionForge Rust session service ready");

    let mut connections = JoinSet::new();
    loop {
        let stream = tokio::select! {
            _ = accept_shutdown.recv() => break,
            result = listener.accept() => match result {
                Ok((stream, _)) => stream,
                Err(error) => {
                    eprintln!("session accept failed: {error}");
                    continue;
                }
            },
        };
        let actor = Arc::clone(&actor);
        let websocket_config = config.websocket.clone();
        connections.spawn(async move {
            if let Err(error) = serve_connection(stream, actor, websocket_config).await {
                eprintln!("session websocket closed: {error:?}");
            }
        });
    }
    let _ = timeout(std::time::Duration::from_secs(10), async {
        while connections.join_next().await.is_some() {}
    })
    .await;
}

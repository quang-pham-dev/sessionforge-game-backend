use std::sync::Arc;

use sessionforge_session::{
    config::SessionConfig, connection::RoomActor, grpc::SessionGrpcService, room::Room,
    server::serve_connection,
};
use tokio::net::TcpListener;
use tonic::transport::Server;

#[tokio::main]
async fn main() {
    let config = SessionConfig::from_env();
    let listener = match TcpListener::bind(&config.bind_addr).await {
        Ok(listener) => listener,
        Err(error) => {
            eprintln!("session listener failed: {error}");
            std::process::exit(1);
        }
    };
    let actor = Arc::new(RoomActor::spawn(Room::empty(config.room_id)));
    let grpc_address = config
        .grpc_addr
        .parse()
        .expect("SESSION_GRPC_ADDR must be a valid socket address");
    let grpc_service = SessionGrpcService::new("ws://sessionforge-session:9000", 4).into_server();
    tokio::spawn(async move {
        if let Err(error) = Server::builder()
            .add_service(grpc_service)
            .serve(grpc_address)
            .await
        {
            eprintln!("session gRPC server failed: {error}");
        }
    });
    println!("SessionForge Rust session service ready");

    loop {
        let (stream, _) = match listener.accept().await {
            Ok(connection) => connection,
            Err(error) => {
                eprintln!("session accept failed: {error}");
                continue;
            }
        };
        let actor = Arc::clone(&actor);
        let websocket_config = config.websocket.clone();
        tokio::spawn(async move {
            if let Err(error) = serve_connection(stream, actor, websocket_config).await {
                eprintln!("session websocket closed: {error:?}");
            }
        });
    }
}

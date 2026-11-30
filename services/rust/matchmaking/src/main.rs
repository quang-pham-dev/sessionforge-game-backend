use std::sync::Arc;

use sessionforge_matchmaking::{
    grpc::MatchmakingGrpcService, redis_store::RedisClient, Matchmaking,
};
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
    let service = MatchmakingGrpcService::new(Arc::new(Matchmaking::new(client))).into_server();
    let address = std::env::var("MATCHMAKING_GRPC_ADDR")
        .unwrap_or_else(|_| "0.0.0.0:7002".into())
        .parse()
        .expect("MATCHMAKING_GRPC_ADDR must be a valid socket address");
    println!("SessionForge Rust matchmaking service ready");
    if let Err(error) = Server::builder().add_service(service).serve(address).await {
        eprintln!("matchmaking gRPC server failed: {error}");
        std::process::exit(1);
    }
}

use std::sync::Arc;

use sessionforge_session::{
    config::SessionConfig, connection::RoomActor, room::Room, server::serve_connection,
};
use tokio::net::TcpListener;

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

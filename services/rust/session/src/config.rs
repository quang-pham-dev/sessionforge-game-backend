use crate::server::ServerConfig;

#[derive(Debug, Clone)]
pub struct SessionConfig {
    pub bind_addr: String,
    pub room_id: String,
    pub websocket: ServerConfig,
}

impl SessionConfig {
    pub fn from_env() -> Self {
        Self {
            bind_addr: std::env::var("SESSION_BIND_ADDR").unwrap_or_else(|_| "0.0.0.0:9000".into()),
            room_id: std::env::var("SESSION_ROOM_ID").unwrap_or_else(|_| "room-local".into()),
            websocket: ServerConfig::default(),
        }
    }
}

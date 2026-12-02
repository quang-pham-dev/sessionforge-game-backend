use crate::server::ServerConfig;

#[derive(Clone)]
pub struct SessionConfig {
    pub bind_addr: String,
    pub grpc_addr: String,
    pub room_id: String,
    pub public_endpoint: String,
    pub kafka_brokers: Option<Vec<String>>,
    pub kafka_topic: String,
    pub websocket: ServerConfig,
}

impl SessionConfig {
    pub fn from_env() -> Self {
        Self {
            bind_addr: std::env::var("SESSION_BIND_ADDR").unwrap_or_else(|_| "0.0.0.0:9000".into()),
            grpc_addr: std::env::var("SESSION_GRPC_ADDR").unwrap_or_else(|_| "0.0.0.0:7003".into()),
            room_id: std::env::var("SESSION_ROOM_ID").unwrap_or_else(|_| "room-local".into()),
            public_endpoint: std::env::var("SESSION_PUBLIC_ENDPOINT")
                .unwrap_or_else(|_| "ws://sessionforge-session:9000".into()),
            kafka_brokers: std::env::var("KAFKA_BROKERS").ok().map(|value| {
                value
                    .split(',')
                    .map(str::trim)
                    .filter(|broker| !broker.is_empty())
                    .map(str::to_owned)
                    .collect()
            }),
            kafka_topic: std::env::var("KAFKA_RESULTS_TOPIC")
                .unwrap_or_else(|_| "sessionforge.dungeon-results.v1".into()),
            websocket: ServerConfig::default(),
        }
    }
}

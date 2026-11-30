fn main() {
    let url = std::env::var("REDIS_URL").unwrap_or_else(|_| "redis://127.0.0.1:6379".into());
    let client = match sessionforge_matchmaking::redis_store::RedisClient::connect(&url) {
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
    println!("SessionForge Rust matchmaking service ready");
}

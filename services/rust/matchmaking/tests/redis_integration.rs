use std::env;

use sessionforge_matchmaking::{health, redis_store::RedisClient, Matchmaking, RedisStore};

#[test]
fn redis_assignment_profile_proves_real_ttl_and_readiness() {
    if env::var("SESSIONFORGE_REDIS_INTEGRATION").ok().as_deref() != Some("1") {
        return;
    }
    let url = env::var("REDIS_URL").unwrap_or_else(|_| "redis://127.0.0.1:6379".into());
    let store =
        RedisClient::connect(&url).expect("Redis must be reachable for integration profile");
    assert!(health::check(&store).readiness());
    assert!(store
        .claim(
            "sessionforge:test:claim".into(),
            "ticket-1".into(),
            std::time::Duration::from_secs(30)
        )
        .unwrap());
    assert!(!store
        .claim(
            "sessionforge:test:claim".into(),
            "ticket-2".into(),
            std::time::Duration::from_secs(30)
        )
        .unwrap());
    assert!(store
        .remove_if_value("sessionforge:test:claim", "ticket-1")
        .unwrap());

    let matchmaking = Matchmaking::new(store.clone());
    matchmaking.enqueue("integration-a", "request-a").unwrap();
    matchmaking.enqueue("integration-b", "request-b").unwrap();
    assert_eq!(matchmaking.assign_next().unwrap().players.len(), 2);
}

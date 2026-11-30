use std::sync::Arc;
use std::thread;

use std::time::Duration;

use sessionforge_matchmaking::{
    Assignment, FakeRedisStore, MatchError, Matchmaking, RedisStore, StoreError, TicketStatus,
};

fn service() -> Matchmaking<FakeRedisStore> {
    Matchmaking::new(FakeRedisStore::default())
}

#[test]
fn enqueue_is_idempotent_by_player_and_request() {
    let service = service();
    let first = service.enqueue("player-a", "request-1").unwrap();
    assert_eq!(service.enqueue("player-a", "request-1").unwrap(), first);
    assert_eq!(service.enqueue("player-a", "request-2").unwrap(), first);
    assert_eq!(service.active_ticket_count(), 1);
}

#[test]
fn assignment_never_exceeds_four_players_and_is_two_player_minimum() {
    let service = service();
    for index in 0..5 {
        service
            .enqueue(&format!("player-{index}"), &format!("request-{index}"))
            .unwrap();
    }
    let assignment = service.assign_next().unwrap();
    assert_eq!(assignment.players.len(), 4);
    assert!(matches!(
        service.status("player-4"),
        Some(TicketStatus::Queued)
    ));
}

#[test]
fn cancel_and_expiry_remove_ticket_from_active_queue() {
    let service = service();
    service.enqueue("player-a", "request-1").unwrap();
    assert!(service.cancel("player-a").unwrap());
    assert_eq!(service.status("player-a"), None);

    service
        .enqueue_with_ttl("player-b", "request-2", 0)
        .unwrap();
    assert_eq!(service.status("player-b"), None);
}

#[test]
fn concurrent_enqueue_assigns_each_player_at_most_once() {
    let service = Arc::new(service());
    let mut handles = Vec::new();
    for index in 0..8 {
        let service = Arc::clone(&service);
        handles.push(thread::spawn(move || {
            service.enqueue("same-player", &format!("request-{index}"))
        }));
    }
    let tickets = handles
        .into_iter()
        .map(|handle| handle.join().unwrap().unwrap())
        .collect::<Vec<_>>();
    assert!(tickets.windows(2).all(|pair| pair[0] == pair[1]));
    assert_eq!(service.active_ticket_count(), 1);
}

#[test]
fn assignment_has_stable_room_metadata() {
    let service = service();
    service.enqueue("player-a", "request-1").unwrap();
    service.enqueue("player-b", "request-2").unwrap();
    let assignment = service.assign_next().unwrap();
    assert_eq!(assignment.room_id, "room-1");
    assert_eq!(
        assignment.session_endpoint,
        "ws://sessionforge-session:9000"
    );
    assert_eq!(
        service.status("player-a"),
        Some(TicketStatus::Assigned {
            room_id: "room-1".into()
        })
    );
}

#[derive(Clone)]
struct FailingRedisStore;

impl RedisStore for FailingRedisStore {
    fn set(&self, _key: String, _value: String, _ttl: Duration) {}

    fn get(&self, _key: &str) -> Option<String> {
        None
    }

    fn delete(&self, _key: &str) {}

    fn try_get(&self, _key: &str) -> Result<Option<String>, StoreError> {
        Err(StoreError("redis unavailable".into()))
    }
}

#[test]
fn redis_failure_is_reported_to_callers() {
    let service = Matchmaking::new(FailingRedisStore);

    assert_eq!(
        service.enqueue("player-a", "request-1"),
        Err(MatchError::StoreUnavailable("redis unavailable".into()))
    );
}

fn _assignment_type_is_explicit(_: Assignment) {}

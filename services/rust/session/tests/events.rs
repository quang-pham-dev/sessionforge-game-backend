use sessionforge_dungeon_mode::DungeonResult;
use sessionforge_session::events::{
    publish_terminal_once, publish_terminal_once_with_players, KafkaEventPublisher,
    MemoryPublisher, TerminalEvent,
};

#[test]
fn terminal_event_has_stable_id_and_is_deduplicated() {
    let mut publisher = MemoryPublisher::default();
    let result = DungeonResult::Completed { reward_points: 100 };
    publish_terminal_once(&mut publisher, "room-1", result.clone()).unwrap();
    publish_terminal_once(&mut publisher, "room-1", result).unwrap();
    assert_eq!(publisher.events.len(), 1);
    assert_eq!(publisher.events[0].event_id, "room-1:terminal:v1");
    assert_eq!(publisher.events[0].event_type, "dungeon.completed.v1");
}

#[test]
fn terminal_event_serializes_room_rewards_for_all_players() {
    let mut publisher = MemoryPublisher::default();
    publish_terminal_once(
        &mut publisher,
        "room-1",
        DungeonResult::Completed { reward_points: 100 },
    )
    .unwrap();

    let payload = publisher.events[0]
        .to_json(&["player-a".into(), "player-b".into()])
        .unwrap();
    let payload = String::from_utf8(payload).unwrap();
    assert!(payload.contains("\"event_id\":\"room-1:terminal:v1\""));
    assert!(payload.contains("\"event_type\":\"dungeon.completed.v1\""));
    assert!(payload.contains("\"player_ids\":[\"player-a\",\"player-b\"]"));
    assert!(payload.contains("\"xp\":50"));
    assert!(payload.contains("\"reward_points\":100"));
}

#[test]
fn kafka_publisher_deduplicates_terminal_event_ids_before_queueing() {
    let (mut publisher, mut receiver) = KafkaEventPublisher::new("results", 2);
    let players = vec!["player-a".to_owned(), "player-b".to_owned()];
    let result = DungeonResult::Completed { reward_points: 100 };
    publish_terminal_once_with_players(&mut publisher, "room-1", &players, result.clone()).unwrap();
    publish_terminal_once_with_players(&mut publisher, "room-1", &players, result).unwrap();

    let event = receiver.try_recv().unwrap();
    assert_eq!(event.event_id, "room-1:terminal:v1");
    assert!(receiver.try_recv().is_err());
}

#[tokio::test]
async fn kafka_publisher_publishes_terminal_event_to_real_broker() {
    if std::env::var("SESSIONFORGE_RUST_KAFKA_INTEGRATION").as_deref() != Ok("1") {
        return;
    }

    use std::time::{Duration, SystemTime, UNIX_EPOCH};

    let brokers = std::env::var("KAFKA_BROKERS")
        .unwrap_or_else(|_| "localhost:9092".to_owned())
        .split(',')
        .map(str::trim)
        .filter(|broker| !broker.is_empty())
        .map(str::to_owned)
        .collect::<Vec<_>>();
    let topic = "sessionforge.dungeon-results.v1".to_owned();
    let run_id = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap()
        .as_nanos()
        .to_string();
    let event_id = format!("rust-integration-{run_id}:terminal:v1");
    let (mut publisher, receiver) = KafkaEventPublisher::new(topic.clone(), 2);
    let publisher_task = tokio::spawn(KafkaEventPublisher::run(
        receiver,
        brokers.clone(),
        topic.clone(),
    ));

    tokio::time::sleep(Duration::from_millis(500)).await;
    let event = TerminalEvent {
        event_id,
        event_type: "dungeon.completed.v1",
        room_id: format!("rust-integration-{run_id}"),
        result: DungeonResult::Completed { reward_points: 100 },
        player_ids: vec!["rust-player".to_owned()],
    };
    publish_terminal_once_with_players(
        &mut publisher,
        &event.room_id,
        &event.player_ids,
        event.result.clone(),
    )
    .unwrap();
    drop(publisher);

    tokio::time::timeout(Duration::from_secs(10), publisher_task)
        .await
        .unwrap()
        .unwrap()
        .unwrap();
}

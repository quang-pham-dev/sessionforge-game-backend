use sessionforge_dungeon_mode::DungeonResult;
use sessionforge_session::events::{publish_terminal_once, MemoryPublisher};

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
    assert!(payload.contains("\"reward_points\":100"));
}

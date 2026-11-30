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

use sessionforge_session::{
    protocol::ClientCommand,
    room::{Room, RoomError, RoomStatus},
};

fn room() -> Room {
    Room::new("room-1", ["player-a", "player-b"])
}

#[test]
fn room_transitions_and_enforces_capacity() {
    let mut room = Room::empty("room-1");
    assert_eq!(room.status(), RoomStatus::Creating);
    room.join("player-a").unwrap();
    assert_eq!(room.status(), RoomStatus::Waiting);
    room.join("player-b").unwrap();
    assert_eq!(room.status(), RoomStatus::Running);
    room.join("player-c").unwrap();
    room.join("player-d").unwrap();
    assert_eq!(room.join("player-e"), Err(RoomError::CapacityReached));
    assert_eq!(room.join("player-a"), Err(RoomError::DuplicateJoin));
}

#[test]
fn reconnect_recovers_latest_snapshot() {
    let mut room = room();
    let token = room.disconnect("player-a").unwrap();
    room.apply(ClientCommand::Move {
        player_id: "player-b".into(),
        sequence: 0,
        dx: 1,
        dy: 0,
    })
    .unwrap();
    let recovered = room.reconnect("player-a", &token).unwrap();
    assert_eq!(recovered.room_id, "room-1");
    assert_eq!(recovered.snapshot, room.snapshot());
}

#[test]
fn room_uses_the_declared_member_ids_for_authoritative_commands() {
    let mut room = Room::new("room-custom", ["alpha", "bravo"]);
    room.apply(ClientCommand::Move {
        player_id: "alpha".into(),
        sequence: 0,
        dx: 1,
        dy: 0,
    })
    .unwrap();
    assert_eq!(room.snapshot().players[0].player_id, "alpha");
}

#[test]
fn empty_room_binds_authoritative_game_to_runtime_members() {
    let mut room = Room::empty("room-runtime");
    room.join("identity-player-a").unwrap();
    room.join("identity-player-b").unwrap();

    room.apply(ClientCommand::Attack {
        player_id: "identity-player-a".into(),
        sequence: 0,
        enemy_id: 1,
        damage: 100,
    })
    .unwrap();

    assert!(room.take_terminal_result().is_some());
}

#[test]
fn terminal_result_is_emitted_once_and_room_closes() {
    let mut room = room();
    room.apply(ClientCommand::Attack {
        player_id: "player-a".into(),
        sequence: 0,
        enemy_id: 1,
        damage: 100,
    })
    .unwrap();
    assert!(room.take_terminal_result().is_some());
    assert!(room.take_terminal_result().is_none());
    room.close();
    assert_eq!(room.status(), RoomStatus::Closed);
}

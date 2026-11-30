use std::time::{Duration, Instant};

use sessionforge_matchmaking::{FakeRedisStore, Matchmaking};
use sessionforge_session::{protocol::ClientCommand, room::Room};

pub fn run_happy_path() -> &'static str {
    let matchmaking = Matchmaking::new(FakeRedisStore::default());
    matchmaking.enqueue("player-a", "request-a").unwrap();
    matchmaking.enqueue("player-b", "request-b").unwrap();
    let assignment = matchmaking.assign_next().unwrap();
    assert_eq!(assignment.players.len(), 2);

    let mut room = Room::new(&assignment.room_id, ["player-a", "player-b"]);
    room.apply(ClientCommand::Move {
        player_id: "player-a".into(),
        sequence: 0,
        dx: 1,
        dy: 0,
    })
    .unwrap();
    let reconnect_token = room.disconnect("player-a").unwrap();
    room.reconnect("player-a", &reconnect_token).unwrap();
    room.apply(ClientCommand::Attack {
        player_id: "player-a".into(),
        sequence: 1,
        enemy_id: 1,
        damage: 100,
    })
    .unwrap();
    assert!(room.take_terminal_result().is_some());
    "passed"
}

pub fn run_four_player_capacity_path() -> bool {
    let matchmaking = Matchmaking::new(FakeRedisStore::default());
    for player in ["a", "b", "c", "d", "e"] {
        matchmaking.enqueue(player, player).unwrap();
    }
    matchmaking.assign_next().unwrap().players.len() == 4 && matchmaking.status("e").is_some()
}

pub fn run_invalid_command_path() -> bool {
    let mut room = Room::new("room-invalid", ["player-a", "player-b"]);
    let before = room.snapshot();
    let result = room.apply(ClientCommand::Move {
        player_id: "player-a".into(),
        sequence: 0,
        dx: 9,
        dy: 0,
    });
    result.is_err() && room.snapshot() == before
}

pub fn run_load_scenario() -> Duration {
    let started = Instant::now();
    for index in 0..100 {
        let mut room = Room::new(format!("room-{index}"), ["player-a", "player-b"]);
        room.apply(ClientCommand::Attack {
            player_id: "player-a".into(),
            sequence: 0,
            enemy_id: 1,
            damage: 100,
        })
        .unwrap();
        assert!(room.take_terminal_result().is_some());
    }
    started.elapsed()
}

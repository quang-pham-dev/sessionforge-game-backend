use sessionforge_dungeon_mode::DungeonResult;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ClientCommand {
    Move {
        player_id: String,
        sequence: u64,
        dx: i32,
        dy: i32,
    },
    Attack {
        player_id: String,
        sequence: u64,
        enemy_id: u32,
        damage: i32,
    },
    Ping,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ServerMessage {
    Snapshot {
        room_id: String,
        enemy_health: i32,
    },
    Joined {
        room_id: String,
        reconnect_token: String,
    },
    Finished(DungeonResult),
    Pong,
    Ping,
    Error(String),
}

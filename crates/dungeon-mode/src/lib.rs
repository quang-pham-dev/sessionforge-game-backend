use sessionforge_game_runtime::{GameError, GameMode};

const TIME_LIMIT_MS: u64 = 60_000;
const INITIAL_ENEMY_HEALTH: i32 = 100;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DungeonCommand {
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
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PlayerSnapshot {
    pub player_id: String,
    pub position: (i32, i32),
    pub next_sequence: u64,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DungeonSnapshot {
    pub elapsed_ms: u64,
    pub players: Vec<PlayerSnapshot>,
    pub enemy_health: i32,
    pub terminated: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DungeonResult {
    Completed { reward_points: u32 },
    Failed { reason: &'static str },
}

#[derive(Debug, Clone)]
struct PlayerState {
    player_id: String,
    position: (i32, i32),
    next_sequence: u64,
}

#[derive(Debug, Clone)]
pub struct DungeonMode {
    elapsed_ms: u64,
    players: Vec<PlayerState>,
    enemy_health: i32,
    result: Option<DungeonResult>,
}

impl DungeonMode {
    pub fn new<const N: usize>(player_ids: [&str; N]) -> Self {
        assert!(
            (2..=4).contains(&N),
            "dungeon rooms require two to four players"
        );
        let mut players = player_ids
            .into_iter()
            .map(|player_id| PlayerState {
                player_id: player_id.to_owned(),
                position: (0, 0),
                next_sequence: 0,
            })
            .collect::<Vec<_>>();
        players.sort_by(|left, right| left.player_id.cmp(&right.player_id));
        Self {
            elapsed_ms: 0,
            players,
            enemy_health: INITIAL_ENEMY_HEALTH,
            result: None,
        }
    }

    fn player_index(&self, player_id: &str) -> Result<usize, GameError> {
        self.players
            .iter()
            .position(|player| player.player_id == player_id)
            .ok_or(GameError::NotMember)
    }

    fn validate_sequence(&self, index: usize, received: u64) -> Result<(), GameError> {
        let expected = self.players[index].next_sequence;
        if expected != received {
            return Err(GameError::InvalidSequence { expected, received });
        }
        Ok(())
    }
}

impl GameMode for DungeonMode {
    type Command = DungeonCommand;
    type Snapshot = DungeonSnapshot;
    type Result = DungeonResult;

    fn apply_command(&mut self, command: Self::Command) -> Result<(), GameError> {
        if self.result.is_some() {
            return Err(GameError::AlreadyTerminated);
        }
        match command {
            DungeonCommand::Move {
                player_id,
                sequence,
                dx,
                dy,
            } => {
                let index = self.player_index(&player_id)?;
                self.validate_sequence(index, sequence)?;
                if !(-1..=1).contains(&dx) || !(-1..=1).contains(&dy) || (dx == 0 && dy == 0) {
                    return Err(GameError::InvalidCommand(
                        "movement delta is outside the authoritative step limit".into(),
                    ));
                }
                self.players[index].position.0 += dx;
                self.players[index].position.1 += dy;
                self.players[index].next_sequence += 1;
            }
            DungeonCommand::Attack {
                player_id,
                sequence,
                enemy_id,
                damage,
            } => {
                let index = self.player_index(&player_id)?;
                self.validate_sequence(index, sequence)?;
                if enemy_id != 1 || !(1..=100).contains(&damage) {
                    return Err(GameError::InvalidCommand(
                        "attack target or damage is invalid".into(),
                    ));
                }
                self.enemy_health = (self.enemy_health - damage).max(0);
                self.players[index].next_sequence += 1;
                if self.enemy_health == 0 {
                    self.result = Some(DungeonResult::Completed { reward_points: 100 });
                }
            }
        }
        Ok(())
    }

    fn tick(&mut self, delta_ms: u64) {
        if self.result.is_some() {
            return;
        }
        self.elapsed_ms = self.elapsed_ms.saturating_add(delta_ms);
        if self.elapsed_ms > TIME_LIMIT_MS {
            self.result = Some(DungeonResult::Failed {
                reason: "time_limit",
            });
        }
    }

    fn snapshot(&self) -> DungeonSnapshot {
        DungeonSnapshot {
            elapsed_ms: self.elapsed_ms,
            players: self
                .players
                .iter()
                .map(|player| PlayerSnapshot {
                    player_id: player.player_id.clone(),
                    position: player.position,
                    next_sequence: player.next_sequence,
                })
                .collect(),
            enemy_health: self.enemy_health,
            terminated: self.result.is_some(),
        }
    }

    fn terminal_result(&self) -> Option<Self::Result> {
        self.result.clone()
    }
}

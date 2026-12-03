use std::collections::BTreeMap;

use sessionforge_dungeon_mode::{DungeonCommand, DungeonMode, DungeonResult, DungeonSnapshot};
use sessionforge_game_runtime::{GameError, GameMode};

use crate::protocol::ClientCommand;

const MAX_PLAYERS: usize = 4;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum RoomStatus {
    Creating,
    Waiting,
    Running,
    Finished,
    Closed,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum RoomError {
    CapacityReached,
    DuplicateJoin,
    NotMember,
    InvalidReconnectToken,
    Finished,
    Closed,
    Game(GameError),
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReconnectSnapshot {
    pub room_id: String,
    pub snapshot: DungeonSnapshot,
}

#[derive(Debug, Clone)]
struct Member {
    token: String,
    connected: bool,
}

pub struct Room {
    room_id: String,
    status: RoomStatus,
    members: BTreeMap<String, Member>,
    game: DungeonMode,
    terminal_result: Option<DungeonResult>,
}

impl Room {
    pub fn empty(room_id: impl Into<String>) -> Self {
        Self {
            room_id: room_id.into(),
            status: RoomStatus::Creating,
            members: BTreeMap::new(),
            game: DungeonMode::new(["player-a", "player-b"]),
            terminal_result: None,
        }
    }

    pub fn new(room_id: impl Into<String>, players: [&str; 2]) -> Self {
        let mut room = Self {
            room_id: room_id.into(),
            status: RoomStatus::Creating,
            members: BTreeMap::new(),
            game: DungeonMode::new(players),
            terminal_result: None,
        };
        for player in players {
            room.join(player).expect("valid initial room member");
        }
        room
    }

    pub fn status(&self) -> RoomStatus {
        self.status
    }

    pub fn id(&self) -> &str {
        &self.room_id
    }

    pub fn join(&mut self, player_id: &str) -> Result<String, RoomError> {
        if self.status == RoomStatus::Closed {
            return Err(RoomError::Closed);
        }
        if self.status == RoomStatus::Finished {
            return Err(RoomError::Finished);
        }
        if self.members.contains_key(player_id) {
            return Err(RoomError::DuplicateJoin);
        }
        if self.members.len() >= MAX_PLAYERS {
            return Err(RoomError::CapacityReached);
        }
        let token = format!("reconnect:{}:{}", self.room_id, self.members.len());
        self.members.insert(
            player_id.to_owned(),
            Member {
                token: token.clone(),
                connected: true,
            },
        );
        if self.members.len() == 2 {
            let players = self.members.keys().map(String::as_str).collect::<Vec<_>>();
            self.game = DungeonMode::new([players[0], players[1]]);
        }
        self.status = if self.members.len() >= 2 {
            RoomStatus::Running
        } else {
            RoomStatus::Waiting
        };
        Ok(token)
    }

    pub fn disconnect(&mut self, player_id: &str) -> Result<String, RoomError> {
        let member = self
            .members
            .get_mut(player_id)
            .ok_or(RoomError::NotMember)?;
        member.connected = false;
        Ok(member.token.clone())
    }

    pub fn reconnect(
        &mut self,
        player_id: &str,
        token: &str,
    ) -> Result<ReconnectSnapshot, RoomError> {
        let member = self
            .members
            .get_mut(player_id)
            .ok_or(RoomError::NotMember)?;
        if member.token != token {
            return Err(RoomError::InvalidReconnectToken);
        }
        member.connected = true;
        Ok(ReconnectSnapshot {
            room_id: self.room_id.clone(),
            snapshot: self.snapshot(),
        })
    }

    pub fn apply(&mut self, command: ClientCommand) -> Result<(), RoomError> {
        if self.status == RoomStatus::Closed {
            return Err(RoomError::Closed);
        }
        if self.status == RoomStatus::Finished {
            return Err(RoomError::Finished);
        }
        let command = match command {
            ClientCommand::Move {
                player_id,
                sequence,
                dx,
                dy,
            } => DungeonCommand::Move {
                player_id,
                sequence,
                dx,
                dy,
            },
            ClientCommand::Attack {
                player_id,
                sequence,
                enemy_id,
                damage,
            } => DungeonCommand::Attack {
                player_id,
                sequence,
                enemy_id,
                damage,
            },
            ClientCommand::Ping => return Ok(()),
        };
        let player_id = match &command {
            DungeonCommand::Move { player_id, .. } | DungeonCommand::Attack { player_id, .. } => {
                player_id
            }
            DungeonCommand::EnemyAttack { .. } => {
                return Err(RoomError::Game(GameError::InvalidCommand(
                    "enemy attacks are server-side".into(),
                )))
            }
        };
        if !self.members.contains_key(player_id) {
            return Err(RoomError::NotMember);
        }
        self.game.apply_command(command).map_err(RoomError::Game)?;
        self.capture_terminal();
        Ok(())
    }

    pub fn tick(&mut self, delta_ms: u64) {
        if self.status != RoomStatus::Running {
            return;
        }
        self.game.tick(delta_ms);
        self.capture_terminal();
    }

    pub fn snapshot(&self) -> DungeonSnapshot {
        self.game.snapshot()
    }

    pub fn take_terminal_result(&mut self) -> Option<DungeonResult> {
        self.terminal_result.take()
    }

    pub fn close(&mut self) {
        self.status = RoomStatus::Closed;
    }

    fn capture_terminal(&mut self) {
        if self.game.terminal_result().is_some() {
            self.status = RoomStatus::Finished;
            if self.terminal_result.is_none() {
                self.terminal_result = self.game.terminal_result();
            }
        }
    }
}

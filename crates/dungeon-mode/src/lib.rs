use sessionforge_game_runtime::{GameError, GameMode, ModeMetadata};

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
    EnemyAttack {
        enemy_id: u32,
        target_player_id: String,
        damage: i32,
    },
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PlayerSnapshot {
    pub player_id: String,
    pub position: (i32, i32),
    pub next_sequence: u64,
    pub health: i32,
    pub dead: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct EnemySnapshot {
    pub enemy_id: u32,
    pub health: i32,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct LootDrop {
    pub item_id: String,
    pub amount: u32,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DungeonSnapshot {
    pub elapsed_ms: u64,
    pub players: Vec<PlayerSnapshot>,
    pub enemy_health: i32,
    pub enemies: Vec<EnemySnapshot>,
    pub loot: Vec<LootDrop>,
    pub terminated: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DungeonResult {
    Completed { reward_points: u32 },
    Failed { reason: &'static str },
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DungeonConfig {
    pub seed: u64,
    pub enemy_healths: Vec<i32>,
    pub player_health: i32,
    pub attack_cooldown_ms: u64,
}

impl DungeonConfig {
    pub fn new(seed: u64, enemy_healths: Vec<i32>) -> Self {
        Self {
            seed,
            enemy_healths,
            player_health: 100,
            attack_cooldown_ms: 0,
        }
    }

    pub fn with_player_health(mut self, health: i32) -> Self {
        self.player_health = health;
        self
    }

    pub fn with_attack_cooldown(mut self, cooldown_ms: u64) -> Self {
        self.attack_cooldown_ms = cooldown_ms;
        self
    }
}

#[derive(Debug, Clone)]
struct PlayerState {
    player_id: String,
    position: (i32, i32),
    next_sequence: u64,
    health: i32,
    last_attack_at: Option<u64>,
}

#[derive(Debug, Clone)]
struct EnemyState {
    enemy_id: u32,
    health: i32,
    initial_health: i32,
}

#[derive(Debug, Clone)]
pub struct DungeonMode {
    elapsed_ms: u64,
    players: Vec<PlayerState>,
    enemies: Vec<EnemyState>,
    config: DungeonConfig,
    loot: Vec<LootDrop>,
    result: Option<DungeonResult>,
}

impl DungeonMode {
    pub fn metadata() -> ModeMetadata {
        ModeMetadata::new("coop-dungeon", 1, 2, 4, 50)
    }

    pub fn new<const N: usize>(player_ids: [&str; N]) -> Self {
        Self::new_with_config(
            player_ids,
            DungeonConfig::new(1, vec![INITIAL_ENEMY_HEALTH]),
        )
    }

    pub fn new_with_config<const N: usize>(player_ids: [&str; N], config: DungeonConfig) -> Self {
        assert!(
            (2..=4).contains(&N),
            "dungeon rooms require two to four players"
        );
        assert!(
            !config.enemy_healths.is_empty()
                && config.enemy_healths.iter().all(|health| *health > 0)
                && config.player_health > 0,
            "dungeon config must contain positive health values"
        );
        let mut players = player_ids
            .into_iter()
            .map(|player_id| PlayerState {
                player_id: player_id.to_owned(),
                position: (0, 0),
                next_sequence: 0,
                health: config.player_health,
                last_attack_at: None,
            })
            .collect::<Vec<_>>();
        players.sort_by(|left, right| left.player_id.cmp(&right.player_id));
        let enemies = config
            .enemy_healths
            .iter()
            .enumerate()
            .map(|(index, health)| EnemyState {
                enemy_id: index as u32 + 1,
                health: *health,
                initial_health: *health,
            })
            .collect();
        Self {
            elapsed_ms: 0,
            players,
            enemies,
            config,
            loot: Vec::new(),
            result: None,
        }
    }

    pub fn preview_loot(&self) -> Vec<LootDrop> {
        let total_health = self
            .enemies
            .iter()
            .map(|enemy| enemy.initial_health as u64)
            .sum::<u64>();
        vec![LootDrop {
            item_id: format!("dungeon-shard-{}", self.config.seed % 3),
            amount: ((self.config.seed ^ total_health) % 5 + 1) as u32,
        }]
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
                    if !self.enemies.iter().any(|enemy| enemy.enemy_id == enemy_id)
                        || !(1..=100).contains(&damage)
                    {
                        return Err(GameError::InvalidCommand(
                            "attack target or damage is invalid".into(),
                        ));
                    }
                }
                if let Some(last_attack_at) = self.players[index].last_attack_at {
                    if self.elapsed_ms.saturating_sub(last_attack_at)
                        < self.config.attack_cooldown_ms
                    {
                        return Err(GameError::InvalidCommand("attack is on cooldown".into()));
                    }
                }
                let enemy = self
                    .enemies
                    .iter_mut()
                    .find(|enemy| enemy.enemy_id == enemy_id)
                    .expect("validated enemy target");
                enemy.health = (enemy.health - damage).max(0);
                self.players[index].next_sequence += 1;
                self.players[index].last_attack_at = Some(self.elapsed_ms);
                if self.enemies.iter().all(|enemy| enemy.health == 0) {
                    let reward_points = self
                        .enemies
                        .iter()
                        .map(|enemy| enemy.initial_health as u32)
                        .sum();
                    self.loot = self.preview_loot();
                    self.result = Some(DungeonResult::Completed { reward_points });
                }
            }
            DungeonCommand::EnemyAttack {
                enemy_id,
                target_player_id,
                damage,
            } => {
                if !self
                    .enemies
                    .iter()
                    .any(|enemy| enemy.enemy_id == enemy_id && enemy.health > 0)
                    || !(1..=100).contains(&damage)
                {
                    return Err(GameError::InvalidCommand("enemy attack is invalid".into()));
                }
                let index = self.player_index(&target_player_id)?;
                self.players[index].health = (self.players[index].health - damage).max(0);
                if self.players.iter().all(|player| player.health == 0) {
                    self.result = Some(DungeonResult::Failed {
                        reason: "party_wipe",
                    });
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
                    health: player.health,
                    dead: player.health == 0,
                })
                .collect(),
            enemy_health: self.enemies.first().map(|enemy| enemy.health).unwrap_or(0),
            enemies: self
                .enemies
                .iter()
                .map(|enemy| EnemySnapshot {
                    enemy_id: enemy.enemy_id,
                    health: enemy.health,
                })
                .collect(),
            loot: self.loot.clone(),
            terminated: self.result.is_some(),
        }
    }

    fn terminal_result(&self) -> Option<Self::Result> {
        self.result.clone()
    }
}

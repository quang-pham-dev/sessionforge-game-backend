use std::collections::BTreeMap;

use crate::{GameError, GameMode};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ModeMetadata {
    pub mode_id: String,
    pub version: u32,
    pub min_players: u8,
    pub max_players: u8,
    pub tick_ms: u64,
}

impl ModeMetadata {
    pub fn new(
        mode_id: impl Into<String>,
        version: u32,
        min_players: u8,
        max_players: u8,
        tick_ms: u64,
    ) -> Self {
        Self {
            mode_id: mode_id.into(),
            version,
            min_players,
            max_players,
            tick_ms,
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct ModeConfig {
    pub seed: u64,
}

pub trait RegisteredMode: GameMode + Sized {
    fn metadata() -> ModeMetadata;
    fn create(config: &ModeConfig) -> Result<Self, GameError>;
}

#[derive(Debug, Default)]
pub struct ModeRegistry {
    modes: BTreeMap<(String, u32), ModeMetadata>,
}

impl ModeRegistry {
    pub fn register<M: RegisteredMode>(&mut self) -> Result<(), GameError> {
        let metadata = M::metadata();
        if metadata.min_players == 0
            || metadata.min_players > metadata.max_players
            || metadata.max_players == 0
            || metadata.tick_ms == 0
        {
            return Err(GameError::InvalidCommand("invalid mode metadata".into()));
        }
        let key = (metadata.mode_id.clone(), metadata.version);
        if self.modes.contains_key(&key) {
            return Err(GameError::InvalidCommand(
                "mode version is already registered".into(),
            ));
        }
        self.modes.insert(key, metadata);
        Ok(())
    }

    pub fn resolve(&self, mode_id: &str, version: u32) -> Result<ModeMetadata, GameError> {
        self.modes
            .get(&(mode_id.to_owned(), version))
            .cloned()
            .ok_or_else(|| {
                if self.modes.keys().any(|(id, _)| id == mode_id) {
                    GameError::InvalidCommand("mode version is not registered".into())
                } else {
                    GameError::InvalidCommand("mode is not registered".into())
                }
            })
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReplayRecord {
    pub sequence: u64,
    pub payload: Vec<u8>,
}

impl ReplayRecord {
    pub fn new(sequence: u64, payload: &[u8]) -> Self {
        Self {
            sequence,
            payload: payload.to_vec(),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReplayLog {
    pub metadata: ModeMetadata,
    pub seed: u64,
    pub records: Vec<ReplayRecord>,
}

impl ReplayLog {
    pub fn new(metadata: ModeMetadata, seed: u64, records: Vec<ReplayRecord>) -> Self {
        Self {
            metadata,
            seed,
            records,
        }
    }

    pub fn state_hash(&self) -> u64 {
        let mut hash = 0xcbf29ce484222325u64;
        for byte in self.metadata.mode_id.as_bytes() {
            hash = fnv1a(hash, *byte);
        }
        for value in [
            self.seed,
            self.metadata.version as u64,
            self.metadata.min_players as u64,
            self.metadata.max_players as u64,
            self.metadata.tick_ms,
        ] {
            for byte in value.to_le_bytes() {
                hash = fnv1a(hash, byte);
            }
        }
        for record in &self.records {
            for byte in record.sequence.to_le_bytes() {
                hash = fnv1a(hash, byte);
            }
            for byte in &record.payload {
                hash = fnv1a(hash, *byte);
            }
        }
        hash
    }
}

fn fnv1a(hash: u64, byte: u8) -> u64 {
    (hash ^ u64::from(byte)).wrapping_mul(0x100000001b3)
}

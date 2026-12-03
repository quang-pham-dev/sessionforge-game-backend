//! Shared deterministic runtime contracts for authoritative game modes.

pub mod registry;

pub use registry::{
    ModeConfig, ModeMetadata, ModeRegistry, RegisteredMode, ReplayLog, ReplayRecord,
};

pub trait GameMode {
    type Command;
    type Snapshot: Clone + PartialEq;
    type Result: Clone + PartialEq;

    fn apply_command(&mut self, command: Self::Command) -> Result<(), GameError>;
    fn tick(&mut self, delta_ms: u64);
    fn snapshot(&self) -> Self::Snapshot;
    fn terminal_result(&self) -> Option<Self::Result>;
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum GameError {
    NotMember,
    InvalidSequence { expected: u64, received: u64 },
    InvalidCommand(String),
    AlreadyTerminated,
}

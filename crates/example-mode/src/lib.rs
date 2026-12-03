use sessionforge_game_runtime::{GameError, GameMode, ModeConfig, ModeMetadata, RegisteredMode};

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ExampleCommand {
    Add { amount: i32 },
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ExampleSnapshot {
    pub value: i32,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ExampleResult {
    pub value: i32,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ExampleMode {
    value: i32,
    target: i32,
}

impl GameMode for ExampleMode {
    type Command = ExampleCommand;
    type Snapshot = ExampleSnapshot;
    type Result = ExampleResult;

    fn apply_command(&mut self, command: Self::Command) -> Result<(), GameError> {
        if self.value >= self.target {
            return Err(GameError::AlreadyTerminated);
        }
        match command {
            ExampleCommand::Add { amount } if amount > 0 => {
                self.value = (self.value + amount).min(self.target);
                Ok(())
            }
            ExampleCommand::Add { .. } => {
                Err(GameError::InvalidCommand("amount must be positive".into()))
            }
        }
    }

    fn tick(&mut self, _: u64) {}

    fn snapshot(&self) -> Self::Snapshot {
        ExampleSnapshot { value: self.value }
    }

    fn terminal_result(&self) -> Option<Self::Result> {
        (self.value >= self.target).then_some(ExampleResult { value: self.value })
    }
}

impl RegisteredMode for ExampleMode {
    fn metadata() -> ModeMetadata {
        ModeMetadata::new("example", 1, 1, 2, 50)
    }

    fn create(config: &ModeConfig) -> Result<Self, GameError> {
        if config.seed == 0 {
            return Err(GameError::InvalidCommand("seed must be non-zero".into()));
        }
        Ok(Self {
            value: 0,
            target: (config.seed % 10) as i32 + 1,
        })
    }
}

use sessionforge_game_runtime::{
    GameError, GameMode, ModeConfig, ModeMetadata, ModeRegistry, RegisteredMode, ReplayLog,
    ReplayRecord,
};

#[derive(Debug)]
struct ExampleMode;

impl GameMode for ExampleMode {
    type Command = ();
    type Snapshot = ();
    type Result = ();

    fn apply_command(&mut self, _: Self::Command) -> Result<(), GameError> {
        Ok(())
    }

    fn tick(&mut self, _: u64) {}

    fn snapshot(&self) -> Self::Snapshot {}

    fn terminal_result(&self) -> Option<Self::Result> {
        None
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
        Ok(Self)
    }
}

#[test]
fn registry_resolves_mode_metadata_and_rejects_incompatible_versions() {
    let mut registry = ModeRegistry::default();
    registry.register::<ExampleMode>().unwrap();
    assert!(matches!(
        registry.register::<ExampleMode>(),
        Err(GameError::InvalidCommand(message)) if message.contains("already registered")
    ));

    assert_eq!(
        registry.resolve("example", 1).unwrap(),
        ExampleMode::metadata()
    );
    assert!(matches!(
        registry.resolve("example", 2),
        Err(GameError::InvalidCommand(message)) if message.contains("version")
    ));
    assert!(matches!(
        registry.resolve("missing", 1),
        Err(GameError::InvalidCommand(message)) if message.contains("mode")
    ));
}

#[test]
fn registered_mode_factory_receives_configuration() {
    let mode = ExampleMode::create(&ModeConfig { seed: 7 }).unwrap();
    let _ = mode;
    assert!(ExampleMode::create(&ModeConfig { seed: 0 }).is_err());
}

#[test]
fn replay_log_hash_is_stable_and_changes_when_a_record_changes() {
    let log = ReplayLog::new(
        ExampleMode::metadata(),
        7,
        vec![
            ReplayRecord::new(0, b"move:right"),
            ReplayRecord::new(1, b"wait"),
        ],
    );
    let same = ReplayLog::new(
        ExampleMode::metadata(),
        7,
        vec![
            ReplayRecord::new(0, b"move:right"),
            ReplayRecord::new(1, b"wait"),
        ],
    );
    let changed = ReplayLog::new(
        ExampleMode::metadata(),
        7,
        vec![
            ReplayRecord::new(0, b"move:left"),
            ReplayRecord::new(1, b"wait"),
        ],
    );

    assert_eq!(log.state_hash(), same.state_hash());
    assert_ne!(log.state_hash(), changed.state_hash());
}

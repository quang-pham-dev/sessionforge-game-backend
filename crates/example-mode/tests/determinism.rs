use sessionforge_example_mode::{ExampleCommand, ExampleMode};
use sessionforge_game_runtime::{GameMode, RegisteredMode};

#[test]
fn example_mode_replays_deterministically() {
    let mut left = ExampleMode::create(&sessionforge_game_runtime::ModeConfig { seed: 7 }).unwrap();
    let mut right =
        ExampleMode::create(&sessionforge_game_runtime::ModeConfig { seed: 7 }).unwrap();
    for command in [
        ExampleCommand::Add { amount: 2 },
        ExampleCommand::Add { amount: 6 },
    ] {
        left.apply_command(command.clone()).unwrap();
        right.apply_command(command).unwrap();
    }
    assert_eq!(left.snapshot(), right.snapshot());
    assert_eq!(left.terminal_result(), right.terminal_result());
}

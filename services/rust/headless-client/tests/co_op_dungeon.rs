use sessionforge_headless_client::scenarios::co_op_dungeon::{
    run_four_player_capacity_path, run_happy_path, run_invalid_command_path, run_load_scenario,
};

#[test]
fn two_player_happy_path_completes_with_reconnect() {
    assert_eq!(run_happy_path(), "passed");
}

#[test]
fn four_player_capacity_and_invalid_command_paths_are_safe() {
    assert!(run_four_player_capacity_path());
    assert!(run_invalid_command_path());
}

#[test]
fn small_load_scenario_stays_under_one_second() {
    assert!(run_load_scenario().as_millis() < 1_000);
}

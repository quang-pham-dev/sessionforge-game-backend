use sessionforge_dungeon_mode::{DungeonCommand, DungeonMode, DungeonResult, DungeonSnapshot};
use sessionforge_game_runtime::{GameError, GameMode};

fn mode() -> DungeonMode {
    DungeonMode::new(["player-a", "player-b"])
}

#[test]
fn same_commands_produce_same_snapshot_and_result() {
    let commands = [
        DungeonCommand::Move {
            player_id: "player-a".into(),
            sequence: 0,
            dx: 1,
            dy: 0,
        },
        DungeonCommand::Move {
            player_id: "player-b".into(),
            sequence: 0,
            dx: 0,
            dy: 1,
        },
        DungeonCommand::Attack {
            player_id: "player-a".into(),
            sequence: 1,
            enemy_id: 1,
            damage: 100,
        },
    ];
    let mut left = mode();
    let mut right = mode();
    for command in commands {
        left.apply_command(command.clone()).unwrap();
        right.apply_command(command).unwrap();
    }
    assert_eq!(left.snapshot(), right.snapshot());
    assert_eq!(left.terminal_result(), right.terminal_result());
    assert_eq!(
        left.terminal_result(),
        Some(DungeonResult::Completed { reward_points: 100 })
    );
}

#[test]
fn rejects_membership_sequence_movement_and_damage_violations() {
    let mut game = mode();
    assert_eq!(
        game.apply_command(DungeonCommand::Move {
            player_id: "outsider".into(),
            sequence: 0,
            dx: 0,
            dy: 0
        }),
        Err(GameError::NotMember)
    );
    assert_eq!(
        game.apply_command(DungeonCommand::Move {
            player_id: "player-a".into(),
            sequence: 1,
            dx: 0,
            dy: 0
        }),
        Err(GameError::InvalidSequence {
            expected: 0,
            received: 1
        })
    );
    assert!(matches!(
        game.apply_command(DungeonCommand::Move {
            player_id: "player-a".into(),
            sequence: 0,
            dx: 2,
            dy: 0
        }),
        Err(GameError::InvalidCommand(_))
    ));
    assert!(matches!(
        game.apply_command(DungeonCommand::Attack {
            player_id: "player-a".into(),
            sequence: 0,
            enemy_id: 1,
            damage: 0
        }),
        Err(GameError::InvalidCommand(_))
    ));
    assert!(matches!(
        game.apply_command(DungeonCommand::Attack {
            player_id: "player-a".into(),
            sequence: 0,
            enemy_id: 1,
            damage: 101
        }),
        Err(GameError::InvalidCommand(_))
    ));
}

#[test]
fn rejects_commands_after_completion_and_reports_timeout_failure() {
    let mut completed = mode();
    completed
        .apply_command(DungeonCommand::Attack {
            player_id: "player-a".into(),
            sequence: 0,
            enemy_id: 1,
            damage: 100,
        })
        .unwrap();
    assert_eq!(
        completed.apply_command(DungeonCommand::Move {
            player_id: "player-b".into(),
            sequence: 0,
            dx: 0,
            dy: 0
        }),
        Err(GameError::AlreadyTerminated)
    );

    let mut timed_out = mode();
    timed_out.tick(60_001);
    assert_eq!(
        timed_out.terminal_result(),
        Some(DungeonResult::Failed {
            reason: "time_limit"
        })
    );
}

#[test]
fn snapshots_are_stable_and_include_authoritative_state() {
    let mut game = mode();
    let initial = game.snapshot();
    game.apply_command(DungeonCommand::Move {
        player_id: "player-a".into(),
        sequence: 0,
        dx: 1,
        dy: -1,
    })
    .unwrap();
    let moved = game.snapshot();
    assert_eq!(initial.enemy_health, 100);
    assert_ne!(initial, moved);
    assert_eq!(moved.players[0].position, (1, -1));
}

fn _snapshot_type_is_explicit(_: DungeonSnapshot) {}

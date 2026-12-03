use std::{env, time::Instant};

use sessionforge_session::{connection::RoomActor, protocol::ClientCommand, room::Room};

fn main() {
    let rooms = env_u64("SESSIONFORGE_BENCH_ROOMS", 8) as usize;
    let commands = env_u64("SESSIONFORGE_BENCH_COMMANDS", 1_000);
    let tick_ms = env_u64("SESSIONFORGE_BENCH_TICK_MS", 50);

    let actors = (0..rooms)
        .map(|room_index| {
            let actor = RoomActor::spawn(Room::empty(format!("bench-room-{room_index}")));
            actor
                .join(&format!("bench-player-{room_index}-a"))
                .expect("first benchmark player joins");
            actor
                .join(&format!("bench-player-{room_index}-b"))
                .expect("second benchmark player joins");
            actor
        })
        .collect::<Vec<_>>();

    let mut command_samples = Vec::with_capacity(rooms * commands as usize);
    for sequence in 0..commands {
        for (room_index, actor) in actors.iter().enumerate() {
            let started = Instant::now();
            actor
                .apply(ClientCommand::Move {
                    player_id: format!("bench-player-{room_index}-a"),
                    sequence,
                    dx: 1,
                    dy: 0,
                })
                .expect("benchmark command applies");
            let _ = actor.snapshot().expect("benchmark snapshot returns");
            command_samples.push(started.elapsed().as_nanos());
        }
    }

    let mut tick_samples = Vec::with_capacity(rooms * 100);
    for _ in 0..100 {
        for actor in &actors {
            let started = Instant::now();
            actor.tick(tick_ms).expect("benchmark tick applies");
            tick_samples.push(started.elapsed().as_nanos());
        }
    }

    let mut reconnect_samples = Vec::with_capacity(rooms * 100);
    for _ in 0..100 {
        for (room_index, actor) in actors.iter().enumerate() {
            let player_id = format!("bench-player-{room_index}-a");
            let token = actor
                .disconnect(&player_id)
                .expect("benchmark disconnect applies");
            let started = Instant::now();
            actor
                .reconnect(&player_id, &token)
                .expect("benchmark reconnect applies");
            reconnect_samples.push(started.elapsed().as_nanos());
        }
    }

    println!("benchmark=session_load");
    println!("rooms={rooms} commands_per_room={commands} tick_ms={tick_ms}");
    print_percentiles("command_to_snapshot_ns", &mut command_samples);
    print_percentiles("room_tick_ns", &mut tick_samples);
    print_percentiles("reconnect_ns", &mut reconnect_samples);
}

fn env_u64(key: &str, fallback: u64) -> u64 {
    env::var(key)
        .ok()
        .and_then(|value| value.parse().ok())
        .filter(|value| *value > 0)
        .unwrap_or(fallback)
}

fn print_percentiles(name: &str, samples: &mut [u128]) {
    samples.sort_unstable();
    println!(
        "{name}_p50={} {name}_p95={} {name}_p99={} samples={}",
        percentile(samples, 50),
        percentile(samples, 95),
        percentile(samples, 99),
        samples.len()
    );
}

fn percentile(samples: &[u128], percentile: usize) -> u128 {
    let index = ((samples.len() - 1) * percentile) / 100;
    samples[index]
}

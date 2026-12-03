use std::{env, sync::Arc, time::Instant};

use sessionforge_matchmaking::{FakeRedisStore, Matchmaking};

fn main() {
    let rooms = env_u64("SESSIONFORGE_BENCH_ROOMS", 32) as usize;
    let players_per_room = env_u64("SESSIONFORGE_BENCH_PLAYERS_PER_ROOM", 4) as usize;
    assert!(players_per_room >= 2, "a room needs at least two players");

    let service = Arc::new(Matchmaking::new(FakeRedisStore::default()));
    let mut enqueue_samples = Vec::with_capacity(rooms * players_per_room);
    let mut assignment_samples = Vec::with_capacity(rooms);

    for room_index in 0..rooms {
        for player_index in 0..players_per_room {
            let player_id = format!("bench-player-{room_index}-{player_index}");
            let request_id = format!("bench-request-{room_index}-{player_index}");
            let started = Instant::now();
            service
                .enqueue(&player_id, &request_id)
                .expect("benchmark enqueue applies");
            enqueue_samples.push(started.elapsed().as_nanos());
        }

        let started = Instant::now();
        let assignment = service.assign_next().expect("benchmark assignment applies");
        assert_eq!(assignment.players.len(), players_per_room.min(4));
        assignment_samples.push(started.elapsed().as_nanos());
    }

    println!("benchmark=matchmaking_load");
    println!("rooms={rooms} players_per_room={players_per_room}");
    print_percentiles("enqueue_ns", &mut enqueue_samples);
    print_percentiles("assignment_ns", &mut assignment_samples);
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

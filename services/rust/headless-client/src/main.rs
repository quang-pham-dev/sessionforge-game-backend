fn main() {
    let result = sessionforge_headless_client::scenarios::co_op_dungeon::run_happy_path();
    println!("headless co-op dungeon: {result}");
}

fn main() {
    let proto_root = "../../contracts/proto";
    let protos = [
        "../../contracts/proto/sessionforge/auth/v1/auth.proto",
        "../../contracts/proto/sessionforge/common/v1/common.proto",
        "../../contracts/proto/sessionforge/events/v1/dungeon_events.proto",
        "../../contracts/proto/sessionforge/matchmaking/v1/matchmaking.proto",
        "../../contracts/proto/sessionforge/session/v1/session.proto",
    ];

    for proto in protos {
        println!("cargo:rerun-if-changed={proto}");
    }

    let mut config = prost_build::Config::new();
    config.include_file("sessionforge.rs");
    config
        .compile_protos(&protos, &[proto_root])
        .expect("compile protobuf contracts");
}

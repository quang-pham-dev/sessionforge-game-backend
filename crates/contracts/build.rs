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

    let protoc = protoc_bin_vendored::protoc_bin_path().expect("locate vendored protoc");
    std::env::set_var("PROTOC", protoc);

    tonic_prost_build::configure()
        .include_file("sessionforge.rs")
        .build_client(true)
        .build_server(true)
        .compile_protos(&protos, &[proto_root])
        .expect("compile protobuf contracts");
}

# Changing Contracts

Edit versioned protobuf definitions, regenerate Go/Rust code, run compatibility
checks, and update the relevant API/event documentation in the same change.

Do not edit generated files. A breaking change requires a new versioned package,
migration notes, and a consumer rollout plan.

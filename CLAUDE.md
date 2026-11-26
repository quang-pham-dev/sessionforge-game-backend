# Claude Code Project Entry Point

Read and follow [`AGENTS.md`](AGENTS.md) before exploring or editing this
repository. It is the canonical SessionForge agent workflow and architecture
contract.

Project-local skills are available in `.claude/skills/` and mirror
`.agents/skills/`. Prefer `sessionforge-workflow`, `sessionforge-go`,
`sessionforge-rust`, `sessionforge-game-mode`, `tdd-workflow`, and
`security-review` when their routing conditions apply.

Do not treat the parent `game-backend` checkout as the implementation target.

# Project Agent Skills

`.agents/skills/` is the canonical project-local skill directory for agents
that support the SessionForge repository. The `.claude/skills/` directory is a
Claude Code mirror so Codex-style and Claude-style agents receive the same
project guidance.

When changing a project skill, update both mirrors or run the documented sync
command once one is added. Do not install unrelated global skills into this
repository.

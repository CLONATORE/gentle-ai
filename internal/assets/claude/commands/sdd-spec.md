---
description: Write requirements and acceptance scenarios for an approved SDD change
disable-model-invocation: true
---

Run the `sdd-spec` phase for the change named in `$ARGUMENTS`. Follow the SDD orchestrator instructions installed in `~/.claude/CLAUDE.md` for session setup, change resolution, and artifact storage.

If the native `sdd-spec` sub-agent is available, delegate to it with the change context and selected artifact store. Otherwise, read `~/.claude/skills/sdd-spec/PHASE.md` first and follow its instructions inline.

Return the specification result. Stop after this phase unless the user asks to continue.

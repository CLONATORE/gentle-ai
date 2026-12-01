---
description: Write a proposal for an SDD change
disable-model-invocation: true
---

Run the `sdd-propose` phase for the change named in `$ARGUMENTS`. Follow the SDD orchestrator instructions installed in `~/.claude/CLAUDE.md` for session setup, change resolution, and artifact storage.

If the native `sdd-propose` sub-agent is available, delegate to it with the change context and selected artifact store. Otherwise, read `~/.claude/skills/sdd-propose/PHASE.md` first and follow its instructions inline.

Return the proposal result. Stop after this phase unless the user asks to continue.

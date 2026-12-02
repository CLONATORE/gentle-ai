---
description: Create the task checklist from an SDD specification and design
disable-model-invocation: true
---

Run the `sdd-tasks` phase for the change named in `$ARGUMENTS`. Follow the SDD orchestrator instructions installed in `~/.claude/CLAUDE.md` for session setup, change resolution, and artifact storage.

If the native `sdd-tasks` sub-agent is available, delegate to it with the change context and selected artifact store. Otherwise, read `~/.claude/skills/sdd-tasks/PHASE.md` first and follow its instructions inline.

Return the task checklist result. Stop after this phase unless the user asks to continue.

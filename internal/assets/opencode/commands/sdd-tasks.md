---
description: Create the task checklist from an SDD specification and design
agent: gentle-orchestrator
---

SDD Session Preflight must already be complete. If missing, ask the exact orchestrator preflight prompt and STOP. Follow the installed orchestrator instructions for the project initialization check.

Run only the `sdd-tasks` phase for the change named in `$ARGUMENTS`. Use the completed specification and design and the artifact store selected for this session. Pass the change name, artifact store, and exact skill paths to the phase executor. Follow the configured SDD execution mode and return the phase result before starting another phase.

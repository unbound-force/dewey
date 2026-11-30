---
tag: scaffold-guard
author: jay-flowers
category: gotcha
created_at: 2026-11-30T00:54:17Z
identity: scaffold-guard-20261130T005417-jay-flowers
tier: draft
as_of: "dewey@d56b7ce2cbe8ccb9ee9e82f7ae2301da666f85a7"
---

Scaffolded slash-command and agent text shipped by `dewey init` becomes the prompt of the task tool call that runs it, so opencode-supervisor's protected-state guard applies to the scaffold prose itself: a tool argument containing any protected path token (opencode/supervisor, approvals.json, external-access.json) is blocked in full mode and no approval unblocks it, so a scaffolded command that names the supervisor config by path can never start. Scaffold prose must describe the supervisor config in words, never by path. `TestScaffoldsNameNoSupervisorPath` (scaffold_supervisor_path_test.go, dewey #296) enforces this with substring checks over the embedded `deweySlashCommands` and `deweyAgentDefinitions` maps.

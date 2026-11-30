---
tag: scaffold-parity
author: jay-flowers
category: pattern
created_at: 2026-11-30T00:54:20Z
identity: scaffold-parity-20261130T005420-jay-flowers
tier: draft
as_of: "dewey@d56b7ce2cbe8ccb9ee9e82f7ae2301da666f85a7"
---

Dewey's two-copy scaffold discipline (tracked .opencode file + embedded map entry in agents.go/slash_commands.go) is enforced unevenly: every tracked slash command and curator.md have byte-identity parity tests (TestInitCmd_ScaffoldsDeweyPublishFromMap, TestInitCmd_ScaffoldsDeweyCompileFromMap, TestInitCmd_ScaffoldsDeweyDistillFromMap, TestInitCmd_ScaffoldsDistillAutoCommand, TestInitCmd_ScaffoldsCuratorAgentFromMap), but the tracked .opencode/agents/distiller.md has none — only frontmatter/allowlist property tests run against it, despite the agents.go doc comment claiming cli_test.go asserts parity for all tracked agent copies. Content guards over scaffold text (e.g. TestScaffoldsNameNoSupervisorPath) must therefore scan the tracked copies directly, using the dual-copy labeled-map pattern of TestDistillerAgent_QuestionDenied, until a TestInitCmd_ScaffoldsDistillerAgentFromMap parity test closes the gap.

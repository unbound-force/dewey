---
tag: test-isolation
author: jay-flowers
category: gotcha
created_at: 2026-12-01T16:18:35Z
identity: test-isolation-20261201T161835-jay-flowers
tier: draft
as_of: "dewey@609db3ebeca6da3967ace0c9ee1e47533b22a6a3"
evidence:
  - "dewey#332"
  - "dewey:.uf/artifacts/dispatch/28c018e0-72bb-4ee9-85df-a51ae2d235c3.json"
---

Adding a config read to an existing MCP handler retroactively couples every test that crosses that handler to the machine's user-global config — the isolation has to be audited across all sibling tests, not just the ones gaining new assertions. Observed in dewey PR #332: the rolling_pr handler gained `ReadDistillGroupingConfig` (resolving max_new_per_theme from ~/.config/dewey/config.yaml), and `t.Setenv("XDG_CONFIG_HOME", t.TempDir())` was added to the five tests carrying new assertions while the distill_run_test.go family crossing the same read was left unisolated — the same coupling class that had already produced 6 machine-only tools/distill failures for min_theme_size (learning/distill-20261130T213604). Centralizing the isolation in the shared fixture (distillRunFixture/initRollingPRFixture) or pinning a `distill:` section into fixture vaults removes the per-test remembering that leaves gaps; per learning/testability-20261129T222647, env manipulation belongs in handler-level tests by design, so make it fixture-wide rather than ad hoc.

---
tag: testability
author: jay-flowers
category: pattern
created_at: 2026-11-29T22:26:47Z
identity: testability-20261129T222647-jay-flowers
tier: draft
as_of: "unbound-force/dewey@15e62535717e8d2fa7a13ad2335f4a446248c539"
evidence:
  - "unbound-force/dewey:tools/distill_config.go"
  - "unbound-force/dewey:tools/distill_config_test.go"
  - "unbound-force/dewey#298"
  - "session:b6622e0b-1cbf-45c9-81ac-b780dfe1c2e9"
---

Splitting a config reader into a pure core that takes explicit directory arguments (resolveDistillGroupingConfig(vaultDir, globalDir)) plus a thin env-reading wrapper (ResolveDistillGroupingConfig → embed.GlobalConfigDir()) makes precedence table tests environment-free: no t.Setenv, no XDG_CONFIG_HOME shielding, no dependence on the developer's real global config, and full control over which files exist per case. Reserve env manipulation (t.Setenv of XDG_CONFIG_HOME) for one focused wrapper test and handler-level tests. Demonstrated in tools/distill_config.go and tools/distill_config_test.go (dewey #298).

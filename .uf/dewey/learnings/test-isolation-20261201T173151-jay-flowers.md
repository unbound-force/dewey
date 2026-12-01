---
tag: test-isolation
author: jay-flowers
category: gotcha
created_at: 2026-12-01T17:31:51Z
identity: test-isolation-20261201T173151-jay-flowers
tier: draft
as_of: "dewey@46ca883f4225242934c00741ed6c1fb8f025fae2"
---

When an MCP handler gains a user-level config read (e.g. ReadDistillGroupingConfig resolving the global ~/.config/dewey/config.yaml via embed.GlobalConfigDir), every handler-level test of that endpoint silently starts reading the developer's real global config. Isolate XDG_CONFIG_HOME uniformly across all of the endpoint's tests — not only in the tests whose assertions consume the value — because assertion-insensitivity is incidental: the next assertion someone adds (citations, held counts, summary fields) becomes machine-dependent and fails locally while passing on CI. Seen in dewey PR #332 (distill-synthesize-articles): rolling_pr tests were isolated selectively, leaving TestDistillRun_RoundTrip and three siblings in distill_run_test.go reading real machine state through the handler's newly added ReadDistillGroupingConfig call.

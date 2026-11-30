---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-11-30T18:15:09Z
identity: test-quality-20261130T181509-jay-flowers
tier: draft
as_of: "dewey@c7198a7d22310e1e40fc5064b8be96e7a9130837"
---

When testing a freshness check that replays a recorded parameter into a deterministic recompute (dewey's checkRunFresh replays distillRunState.BacklogFrom into computeScope), design the fixture so every plausible mutation produces a distinct observable count: keep one member outside the recorded bound (so a dropped or ignored bound changes the recomputed set) and a policy lever inside the bound (so a wrongly-accepted moved scope also differs). In TestDistillRun_BacklogFromReplayed the recorded scope is 3, the unbounded recompute 4, and the policy-shifted bounded recompute 1 — three distinct counts let one test pin the bound replay (fresh leg accepts), the dropped-bound refusal, and the moved-scope refusal through count-bearing error-message assertions, each failing under a different regression.

---
tag: test-strategy
author: jay-flowers
category: pattern
created_at: 2026-12-01T16:18:42Z
identity: test-strategy-20261201T161842-jay-flowers
tier: draft
as_of: "dewey@609db3ebeca6da3967ace0c9ee1e47533b22a6a3"
evidence:
  - "dewey#332"
  - "dewey:.uf/artifacts/dispatch/28c018e0-72bb-4ee9-85df-a51ae2d235c3.json"
---

When a pipeline stage's output becomes non-deterministic (an LLM synthesis replaces a deterministic renderer), move the no-op/idempotence check off output comparison and onto a deterministic pre-check over the inputs — "does any new input exist?" — then pin both halves in tests. Dewey PR #332 (spec 018 SC-004 rework) replaced RenderThemeArticle's byte-identical re-render check with selectFreshLearnings: hasChanges = fresh learnings exist, computed without calling the synthesizer. The test pattern: inject a synthesizer whose Synthesize returns errors.New("must not be called") and assert the nothing-new path returns no content and no error (compose level), plus assert remote branch SHA stability across a second run with nothing new (integration level). This keeps SC-004 deterministic even though the article text never is.

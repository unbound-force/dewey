---
tag: go-testing
author: jay-flowers
category: pattern
created_at: 2026-11-30T01:47:15Z
identity: go-testing-20261130T014715-jay-flowers
tier: draft
as_of: "dewey@321182f03cdff770a561ab0775fcd6d8b9b64ff5"
---

To test that a pipeline records partial progress when an external call is killed mid-run, wrap the existing fake runner so the Nth external invocation cancels the run's context and returns the cancellation error the way a killed process would (dewey's cancellingGH embeds *fakeGH, cancels on the second 'gh pr create', returns context.Canceled with exit -1). Then assert three layers: the tool returns an error naming the finished-unit count, the durable artifact records status incomplete with exactly the completed units and touched branches, and no temp files are left behind in the artifact directory. Pair it with a between-units cancellation test that cancels inside the per-unit completion hook and asserts the next unit never starts (count external create calls).

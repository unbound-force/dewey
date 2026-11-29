---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-11-29T19:17:06Z
identity: test-quality-20261129T191706-jay-flowers
tier: draft
as_of: "dewey@e26ee333cf58a12764190d725ea8e9b90cd68241"
---

When a bug fix adds a guard call (e.g. ensureLabels before gh pr create --label), make the scripted test fake model the real tool's failure mode rather than only asserting the guard was called: the dewey fakeGH fails `pr create --label` / `pr edit --add-label` on any label not registered via a prior `label create`, exactly like real gh. This converts every existing and future test that creates PRs into a regression net — forgetting the guard anywhere fails tests at the point of the real-world failure, not at a call-log assertion that only covers the tests that remember to check it. Caveat: scan for the flag at every argument offset (i++), not with paired flag/value stepping (i += 2), or a future valueless flag silently disables the net.

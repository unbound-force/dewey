---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-11-29T18:37:36Z
identity: test-quality-20261129T183736-jay-flowers
tier: draft
as_of: "dewey@f886d88dbc7f0f1b2c719635e345f1d73cd4c33e"
---

When a fix exists to prevent a real tool failure (e.g. gh pr create/edit failing on an unknown label, dewey #295), a scripted test double that accepts the failure's precondition without validating it makes the fix unenforceable: removing or reordering the defensive call passes the suite while real runs fail. In dewey's tools/rolling_pr_test.go, fakeGH intercepts `gh label create` outside the recorded call sequence and records `--label`/`--add-label` args blindly, so `ensureLabels`-before-`pr create` ordering and the editPRBody ensure call have no enforcing test. Rule of thumb: the fake must model the failure mode the fix addresses (here, a label registry populated by label create, consulted by pr create/edit), or the regression test only proves the happy path.

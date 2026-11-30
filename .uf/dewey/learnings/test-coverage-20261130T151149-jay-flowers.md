---
tag: test-coverage
author: jay-flowers
category: pattern
created_at: 2026-11-30T15:11:49Z
identity: test-coverage-20261130T151149-jay-flowers
tier: draft
as_of: "dewey@f7b5040fe9d4e155407a935e356d2a7662de1bde"
---

In dewey's distill tool handlers, when a result field is added to a tool with multiple execution modes (real run vs dry_run), assert the field on each mode's test path, not only the mode the spec scenarios describe. PR #313's rolling_pr `deferred_themes` count is asserted on the real partial-deferral run and on the all-deferred no-op (real and dry), but the dry-run branch's `rollingPRResult(results, "", len(deferred))` with a nonzero deferred count has no test — the dry-run preview is the mode the distiller agent uses for --dry-run, so a regression dropping the count there would ship silently. Spec scenarios enumerate outcomes, not execution modes; coverage of a changed result field should cross both.

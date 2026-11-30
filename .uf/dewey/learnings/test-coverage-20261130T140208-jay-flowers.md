---
tag: test-coverage
author: jay-flowers
category: pattern
created_at: 2026-11-30T14:02:08Z
identity: test-coverage-20261130T140208-jay-flowers
tier: draft
as_of: "dewey@c3b57e08feaf1a2d8fed3fd5a1962134de2a5aa9"
---

In dewey's distill tool handlers, a new result field or behavior change must be tested on every documented input path, not only the path the current agent consumer uses. PR #313 (distill-min-theme-size) added a `deferred` field and theme filtering to both group_learners results, but only the run_id path got tests: the deprecated in_scope path kept running in existing tests with the default config (min_theme_size 1, no deferral), so its changed contract shipped untested even though proposal.md listed it as a modified capability. A deprecated path kept for one release is still a shipped contract for that window — when a handler has a primary and a deprecated input path and a change touches their shared result construction, extend the deprecated-path test (e.g., TestDistillGroupLearners_RecordsGroupingConfig) alongside the new primary-path tests.

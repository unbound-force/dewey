---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-29T22:11:02Z
identity: ci-cd-20261229T221102-jay-flowers
tier: draft
as_of: "dewey@3fec39bc60716ad6273d9e47b8908773563a2293"
---

A SHA-pinned reusable-workflow bump that widens PR-scope classification (dewey PR #464: ship pr-scope.yml v0.14.1→v0.14.2 counting .uf/schemas/ as toolkit output next to .opencode/) shows only a SHA in the consuming repo's diff, so every local enumeration of the skip scope — the caller workflow's header comment and the AGENTS.md CI/CD runbook paragraph — goes silently stale while the gate plumbing itself needs nothing: the boolean `code` output and the fail-closed CI OK case guard absorb the new category unchanged. Update each enumeration in the same bump PR, or replace the enumeration with a pointer to the upstream README so it cannot drift. In dewey, .uf/schemas/ exists on disk (empty, untracked-but-not-ignored) and scaffold-refresh rollouts deploy schema files into it, so the new skip category is reachable in this repo, and no Go test guards .uf/schemas/ contents, so the skip adds no test-bypass hazard today.

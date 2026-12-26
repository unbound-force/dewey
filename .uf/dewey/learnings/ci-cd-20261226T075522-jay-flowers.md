---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-26T07:55:22Z
identity: ci-cd-20261226T075522-jay-flowers
tier: draft
as_of: "dewey@edbd33988d923667df47215a3ce229b123557511"
---

A Dependabot PR that bumps cross-repo reusable-workflow pins carries the upstream repository's commit log verbatim in its body. When that log names a tool restricted by the consuming org's name guard, the guard fails on its PR-body leg even though the diff is clean — the tree passes, the body does not. The guard workflow re-runs on pull_request edited events, so editing the PR body to drop the quoted upstream log clears the check without any code change. When a name/pattern guard is red but a working-tree grep is clean, review the PR title and body next, not the code.

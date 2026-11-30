---
tag: release-pipeline
author: jay-flowers
category: gotcha
created_at: 2026-11-30T01:00:37Z
identity: release-pipeline-20261130T010037-jay-flowers
tier: draft
as_of: "dewey@eb96c840986ba8a9a5bf32338d6f81b90c27534c"
---

Dropping a secret from a SHA-pinned reusable-workflow caller changes the caller/callee contract in a path PR CI never executes, because release workflows are workflow_dispatch-only. When the dropped secret's required/optional status lives only in the callee (a cross-owner repo such as jflowers/ship), verify the fallback at the pinned SHA, and update every local copy of the runbook (AGENTS.md CI/CD section plus the caller workflow's header comment) in the same change so the documented secret set matches the mapping. Treat the first post-merge release dispatch as the verification step and confirm signing/notarization plus the cask check pass; until then the contract change is asserted, not proven.

---
tag: release-pipeline
author: jay-flowers
category: pattern
created_at: 2026-12-26T07:55:23Z
identity: release-pipeline-20261226T075523-jay-flowers
tier: draft
as_of: "dewey@edbd33988d923667df47215a3ce229b123557511"
---

A shared-repo reusable-workflow pin bump is partially self-validating on its own PR: every job that calls the pinned callee (change detection, dependabot automerge) runs the NEW SHA on the PR head, so a green run proves the commit resolves and the no-input caller/callee contract holds — those call sites need no extra verification. A workflow_dispatch-only caller (the release job) is the exception: it forwards inputs, permissions, and name-mapped secrets that no PR check validates, so its contract stays asserted, not proven, until the first post-merge dispatch. Review such bumps by enumerating the dispatch-only caller's forwarded input and secret set against the new callee, and treat the first release dispatch as the verification step.

---
tag: distill
author: jay-flowers
category: gotcha
created_at: 2026-12-28T09:07:52Z
identity: distill-20261228T090752-jay-flowers
tier: draft
as_of: "dewey@22b192e95755149d7d0e31bedaebe54f25ff6e4b"
evidence:
  - "unbound-force/dewey#452"
  - "unbound-force/dewey#457"
validity: "current"
---

Running /dewey-distill-auto from a fork checkout (origin = the fork's main, upstream = unbound-force/dewey where distill PRs actually merge) makes the deterministic scope resolve the fork's origin/main through the gitref precedence chain, and that ref lags upstream. Compiled articles that cite learnings merge on upstream main, so the scope's cited set — computed against the stale fork ref — misses them and already-cited learnings re-enter scope. On 2026-12-28 about 44 of 53 grouped themes were re-admitted this way; SC-004's emptiness check (members already cited at local HEAD) kept each a no-op with no commit or push, so the run stays correct but grouping re-processes the waste. Sync the fork's main before a run — or point vault config or DEWEY_DEFAULT_BRANCH_REF at the upstream default-branch ref — to shrink the next scope.

---
tag: ci-release-pipeline
author: jay-flowers
category: pattern
created_at: 2026-11-28T18:51:36Z
identity: ci-release-pipeline-20261128T185136-jay-flowers
tier: draft
as_of: "dewey@68edf3ef03ee8007506a356bf0ee9f4d420810be"
---

When reviewing a pin-comment-only change (a `uses: owner/repo/workflow@<sha> # <tag>` comment update with the SHA unchanged), grep the whole repo for that exact SHA to confirm ALL workflows converging on the commit land on the same tag. A subset update that fixes one or two callers while another still carries the old comment leaves inconsistent provenance and undermines rollback/pin verification even though each individual file change is correct. In this repo the same SHA was referenced by ci.yml and mega-linter.yml (# main, after v0.11.0) plus release.yml and dependabot-automerge.yml (already # v0.12.0); the reviewed PR fixed exactly the two stale ones, achieving full convergence. Verifying convergence — not just per-file comment accuracy — is the completing check for this class of change.

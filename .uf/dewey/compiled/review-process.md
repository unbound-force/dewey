---
topic: review-process
tier: draft
compiled_at: 2026-12-27T23:36:50Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - review-process-20261102T221805-jay-flowers
  - review-process-20261102T231431-jay-flowers
  - review-process-20261103T203144-jay-flowers
  - review-process-20261110T232704-jay-flowers
---

# review-process

## Verify the PR head before filing findings

In a captured-diff review, the working tree may be checked out at the base commit rather than the PR head, so a local grep is not evidence of the PR’s final content [review-process-20261102T231431-jay-flowers]. Before reporting a missing documentation update, check the diff hunks or confirm that the checkout is at the PR head [review-process-20261102T231431-jay-flowers]. In dewey, a working-tree grep still showed “Ollama, Vertex AI” provider lists in `README.md` and `AGENTS.md` even though the diff showed those exact lines updated at head [review-process-20261102T231431-jay-flowers].

## Pair review fixes with regression tests

Land each review-council fix with a regression test in the same iteration, and make sure the test would fail on the original defect [review-process-20261102T221805-jay-flowers]. Re-review can confirm the fix, but it does not protect against a later refactor reintroducing a defect the suite never caught [review-process-20261102T221805-jay-flowers]. In dewey 017 iteration 2, the doctor embedding-switch fix restored FR-017 behavior for `case "ollama", "", "vertex"` without adding a Vertex doctor test; only the reviewer had caught the original defect [review-process-20261102T221805-jay-flowers].

When review feedback asks for tests that mirror another package’s coverage, verify that the reference suite actually covers the behavior in question [review-process-20261103T203144-jay-flowers]. In dewey PR #144, the HIGH-2 synthesis doctor gateway tests mirrored the embedding gateway suite, but that suite had no unavailable-reason test, so the gap carried over [review-process-20261103T203144-jay-flowers].

## Close documentation reviews at approval

On documentation-only changes in dewey, rewording can give the council’s accuracy-focused reviewers—Guard, Curator, Architect, and Adversary—new claims to check, producing real but progressively smaller findings on each pass [review-process-20261110T232704-jay-flowers]. One review moved from an overbroad umbrella claim to an incorrect “first record” claim, then to a wrong origin attribution from a sibling spec, and finally to LOW polish [review-process-20261110T232704-jay-flowers].

Stop when the verdict is APPROVE WITH ADVISORIES and every remaining finding is LOW polish or explicitly out of scope [review-process-20261110T232704-jay-flowers]. Dewey’s `AGENTS.md` requires minimal to no changes between the council’s APPROVE verdict and PR submission, so further edits can invalidate the approval [review-process-20261110T232704-jay-flowers]. Record residual LOW advisories in the final report and carry them forward as follow-ups rather than dispatching another review [review-process-20261110T232704-jay-flowers].

If a delegated documentation fix fails with a retryable provider connection error, such as `models.corp.redhat.com` being unreachable, retry once; if it still fails, apply the consented fix in the parent session and have the council review the actual resulting text [review-process-20261110T232704-jay-flowers].

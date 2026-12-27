---
topic: opsx-demote-validated-on-regeneration
tier: draft
compiled_at: 2026-12-27T23:35:13Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - opsx-demote-validated-on-regeneration-20261114T174851-jay-flowers
  - opsx-demote-validated-on-regeneration-20261114T174853-jay-flowers
  - opsx-demote-validated-on-regeneration-20261114T174900-jay-flowers
  - opsx-demote-validated-on-regeneration-20261114T174902-jay-flowers
---

# opsx-demote-validated-on-regeneration

## Atomic tier preservation in the store

SQLite evaluates every `SET` expression against the pre-update row, so `store.UpdatePage` can use `tier = CASE WHEN tier = 'validated' AND ? = content_hash THEN 'validated' ELSE ? END` to compare the incoming hash with the stored hash even when `content_hash` is reassigned earlier in the same statement. [opsx-demote-validated-on-regeneration-20261114T174851-jay-flowers] Bind the incoming hash for the equality check before the caller-supplied tier so the store preserves `validated` on equal hashes and otherwise applies the supplied tier, with no read-then-write window. [opsx-demote-validated-on-regeneration-20261114T174851-jay-flowers]

Two empty hashes compare equal because `database/sql` binds empty strings as `''`, not `NULL`, so hash-less writers retain the previous never-demote behavior. [opsx-demote-validated-on-regeneration-20261114T174851-jay-flowers] The PR 145 promotion-race guarantee also holds: a metadata write racing a promotion carries an unchanged hash and therefore preserves `validated`. [opsx-demote-validated-on-regeneration-20261114T174851-jay-flowers] Keep `TestUpdatePage_PreservesValidatedTier` in `store/store_test.go` unmodified; it passes as written and pins the promotion race documented in the original `UpdatePage` comment. [opsx-demote-validated-on-regeneration-20261114T174851-jay-flowers, opsx-demote-validated-on-regeneration-20261114T174902-jay-flowers]

## Compile receipts and cross-spec consistency

The OpenSpec delta for KD-FR-108 originally required both the compile result and article frontmatter to report `validated` after byte-identical regeneration, but the sibling VTB-FR-003 delta prohibited compile from looking up the existing page tier. [opsx-demote-validated-on-regeneration-20261114T174853-jay-flowers] Those clauses could not both be satisfied because frontmatter renders the requested write tier before the store decides whether to preserve the existing tier. [opsx-demote-validated-on-regeneration-20261114T174853-jay-flowers]

The spec review council approved the delta with advisories but missed the contradiction; implementation-phase constitution verification caught it by checking each spec claim against the code and tests. [opsx-demote-validated-on-regeneration-20261114T174853-jay-flowers] The fix changed the spec artifact, not the code: scenario 2 now follows the write-tier receipt contract, and the stored page row is authoritative for the effective tier. [opsx-demote-validated-on-regeneration-20261114T174853-jay-flowers] Check inherited scenario clauses across sibling deltas before archive-time reconciliation folds them into the main spec. [opsx-demote-validated-on-regeneration-20261114T174853-jay-flowers]

## Regression tests

The byte-identical leg of `TestCompile_RecompileTierIsContentBound` in `tools/compile_test.go` needs two compiles in the same wall-clock second because the article’s `compiled_at` frontmatter uses RFC 3339 second precision. [opsx-demote-validated-on-regeneration-20261114T174902-jay-flowers] When the compiles cross a second boundary, the test re-promotes through the real promote gate to model human re-review of changed bytes, and its bounded 20-attempt retry loop fails rather than hanging if it cannot get a same-second pair. [opsx-demote-validated-on-regeneration-20261114T174902-jay-flowers] Consecutive compiles were about 14 ms apart, so the test passes reliably in practice. [opsx-demote-validated-on-regeneration-20261114T174902-jay-flowers]

`TestAutoIndex_ValidatedTierIsContentBound` in `tools/curate_test.go` verifies that equal content is skipped by checking the indexed return count, the tier, and that both `content_hash` and `updated_at` remain unchanged. [opsx-demote-validated-on-regeneration-20261114T174902-jay-flowers] A tier assertion alone would miss a regression that removed the skip, because the store’s `CASE` expression preserves `validated` even if equal-hash content is rewritten. [opsx-demote-validated-on-regeneration-20261114T174902-jay-flowers]

## Delegation notes

In the 2026-11-14 `/uf.unleash` run on the `dewey` repo, `opsx-propose` needed more than 30 minutes of wall-clock time: it timed out at both 10 and 30 minutes while still writing artifacts. [opsx-demote-validated-on-regeneration-20261114T174900-jay-flowers] To resume, re-delegate with explicit “do not regenerate completed artifacts” context; individual `cobalt-crush-dev` tasks fit comfortably within a 20-minute budget. [opsx-demote-validated-on-regeneration-20261114T174900-jay-flowers]

Without a pack parameter, the model-matrix classifier cascade can select `models.corp.redhat.com`, which refused the connection; explicitly specifying `enmaas/rits/zai-org/glm-5-3` resolved the routing problem deterministically. [opsx-demote-validated-on-regeneration-20261114T174900-jay-flowers] In a parented session, the Task tool hits a subagent depth limit, so `/uf.unleash` cannot spawn parallel worktree workers and falls back to sequential `uf_delegate_command` execution for `[P]` tasks. [opsx-demote-validated-on-regeneration-20261114T174900-jay-flowers]

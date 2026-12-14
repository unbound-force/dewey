---
topic: concurrency
tier: draft
compiled_at: 2026-12-14T08:27:18Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - concurrency-20261102T031547-jay-flowers
  - concurrency-20261106T173538-jay-flowers
  - concurrency-20261106T173541-jay-flowers
  - concurrency-20261106T173544-jay-flowers
---

# concurrency

## Guards that cannot share the write lock

When a cache write guard must consult an external store and the locking discipline forbids I/O under the cache mutex, the guard runs before the write lock is acquired, leaving a check-then-act window [concurrency-20261102T031547-jay-flowers]. In Dewey PR 138, `checkStoreBackedWrite` fixed deterministic shadowing caused by consulting a cache that the live read-through path bypassed [concurrency-20261102T031547-jay-flowers]. The fix left a microsecond-scale window in which a concurrent inserter could create the guarded name after the check and a create-if-missing write could still shadow it; checking again under the lock would violate D2 (“store I/O never under `c.mu`”) and risk lock-ordering problems [concurrency-20261102T031547-jay-flowers].

When the guard and write cannot share a lock, record who can race, how long the window lasts, and whether the result is recoverable [concurrency-20261102T031547-jay-flowers]. Prefer a failure mode that leaves content recoverable, such as shadowing without data loss, and record the residual race as a known limitation in the change record [concurrency-20261102T031547-jay-flowers].

## Process locks do not serialize in-process calls

Dewey’s store lock serializes access by separate processes using the same vault, but it does not serialize concurrent MCP tool calls under streamable HTTP that share one store handle [concurrency-20261106T173541-jay-flowers, concurrency-20261106T173544-jay-flowers]. In PR #156, `resolveSupersedesTarget` checks `superseded_by` during `prepareTemporal`, but `linkSuperseded` writes the whole target page back through `store.UpdatePage` using the validation-time snapshot, after the successor’s file write, store insert, and embedding generation [concurrency-20261106T173541-jay-flowers]. That seconds-wide gap lets two concurrent `StoreLearning` calls pass validation for the same target; the later update overwrites the first successor link, violating the one-successor invariant in design D3 [concurrency-20261106T173541-jay-flowers]. Sequential calls still reject an already-superseded target, and the concurrent failure leaves a dangling supersession claim rather than deleting either learning [concurrency-20261106T173541-jay-flowers].

The markdown backup has a separate write leg: `markSupersededFile` reads fresh content but replaces `superseded_by` without rechecking its value [concurrency-20261106T173538-jay-flowers]. A fresh read does not close the race if the code does not re-evaluate the condition that authorized the write [concurrency-20261106T173538-jay-flowers].

## Deferring a race without losing track of the fix

The PR #156 deferral was reasonable because the impact was metadata-only, the design’s Risks section documented the outcome, and the review council rated the race LOW [concurrency-20261106T173538-jay-flowers, concurrency-20261106T173541-jay-flowers, concurrency-20261106T173544-jay-flowers]. The full fix needed new store-layer functionality, so the spec-first and minimal-changes-after-approval rules put it in a follow-up rather than a review-feedback commit [concurrency-20261106T173538-jay-flowers].

A deferred-risk note should name the concurrency the lock **does not** cover, identify the check-to-write window and every affected write leg, and record the candidate serialization point in the design rather than only in the review thread [concurrency-20261106T173541-jay-flowers, concurrency-20261106T173544-jay-flowers]. For supersession, that means naming concurrent in-process MCP calls, not separate processes, and tracking the follow-up in an issue that covers both the store and the markdown backup [concurrency-20261106T173538-jay-flowers, concurrency-20261106T173544-jay-flowers].

Prefer a store-level compare-and-swap over a per-target in-process mutex: it needs no lock registry and covers writers the mutex cannot see [concurrency-20261106T173538-jay-flowers]. Because `superseded_by` lives in the properties JSON under design D1, the store fix needs a conditional update using `json_extract` or a schema change, plus a rows-affected check to tell whether the update won [concurrency-20261106T173538-jay-flowers, concurrency-20261106T173541-jay-flowers]. A store-only fix still leaves the markdown backup free to diverge; because re-ingestion restores only pages missing from the store, the stale markdown can silently become authoritative after `graph.db` is lost [concurrency-20261106T173538-jay-flowers].

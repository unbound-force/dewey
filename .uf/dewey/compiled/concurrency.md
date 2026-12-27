---
topic: concurrency
tier: draft
compiled_at: 2026-12-27T23:26:58Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - concurrency-20261102T031547-jay-flowers
  - concurrency-20261106T173538-jay-flowers
  - concurrency-20261106T173541-jay-flowers
  - concurrency-20261106T173544-jay-flowers
  - concurrency-20261110T232726-jay-flowers
  - concurrency-20261110T232728-jay-flowers
  - concurrency-20261110T234652-jay-flowers
  - concurrency-20261110T234654-jay-flowers
  - concurrency-20261110T234659-jay-flowers
  - concurrency-20261111T034048-jay-flowers
---

# concurrency

## Guards that cannot share the write lock

When a cache write guard must consult an external store and the locking discipline forbids I/O under the cache mutex, the guard runs before the write lock is acquired, leaving a check-then-act window [concurrency-20261102T031547-jay-flowers]. In Dewey PR 138, `checkStoreBackedWrite` fixed deterministic shadowing caused by consulting a cache that the live read-through path bypassed [concurrency-20261102T031547-jay-flowers]. The fix left a microsecond-scale window in which a concurrent inserter could create the guarded name after the check and a create-if-missing write could still shadow it; checking again under the lock would violate D2 (“store I/O never under `c.mu`”) and risk lock-ordering problems [concurrency-20261102T031547-jay-flowers].

When the guard and write cannot share a lock, record who can race, how long the window lasts, and whether the result is recoverable [concurrency-20261102T031547-jay-flowers]. Prefer a failure mode that leaves content recoverable, such as shadowing without data loss, and record the residual race as a known limitation in the change record [concurrency-20261102T031547-jay-flowers].

## Process locks do not serialize in-process calls

Dewey’s store lock serializes access by separate processes using the same vault, but it does not serialize concurrent MCP tool calls under streamable HTTP that share one store handle [concurrency-20261106T173541-jay-flowers, concurrency-20261106T173544-jay-flowers]. In PR #156, `resolveSupersedesTarget` checks `superseded_by` during `prepareTemporal`, but `linkSuperseded` writes the whole target page back through `store.UpdatePage` using the validation-time snapshot, after the successor’s file write, store insert, and embedding generation [concurrency-20261106T173541-jay-flowers]. That seconds-wide gap lets two concurrent `StoreLearning` calls pass validation for the same target; the later update overwrites the first successor link, violating the one-successor invariant in design D3 [concurrency-20261106T173541-jay-flowers]. Sequential calls still reject an already-superseded target, and the concurrent failure leaves a dangling supersession claim rather than deleting either learning [concurrency-20261106T173541-jay-flowers].

The markdown backup has a separate write leg: `markSupersededFile` reads fresh content but replaces `superseded_by` without rechecking its value [concurrency-20261106T173538-jay-flowers]. A fresh read does not close the race if the code does not re-evaluate the condition that authorized the write [concurrency-20261106T173538-jay-flowers].

## Locking each write leg does not make the pair atomic

Taking the same mutex separately for the store and file legs prevents interleaved read-modify-write operations from dropping keys, but it does not stop another writer from completing both legs between them and invalidating the first writer’s guard [concurrency-20261110T232726-jay-flowers]. When Dewey holds `learningPropsMu` separately for each leg, `markStaleUnverified` can pass its store guard, then overwrite `validity: superseded` in the markdown after a supersession has finished both legs [concurrency-20261110T232726-jay-flowers]. The backup then disagrees with the store, and the stale file wins after `graph.db` is lost because `reIngestLearnings` restores only pages missing from the store [concurrency-20261110T232726-jay-flowers].

For a guarded two-leg write, hold the mutex once across both legs so the guard remains valid, or have each leg independently recheck the condition when it writes [concurrency-20261110T232726-jay-flowers]. Moving the lock from a shared helper to its callers changes the helper’s contract: callers must now hold the lock, and a future caller can reintroduce the race without causing a test failure [concurrency-20261110T234654-jay-flowers]. Update the helper’s GoDoc to state that requirement, or wrap the whole operation in a `withLock` helper so callers cannot bypass the critical section [concurrency-20261110T234654-jay-flowers].

## Deferring a race without losing track of the fix

The PR #156 deferral was reasonable because the impact was metadata-only, the design’s Risks section documented the outcome, and the review council rated the race LOW [concurrency-20261106T173538-jay-flowers, concurrency-20261106T173541-jay-flowers, concurrency-20261106T173544-jay-flowers]. The full fix needed new store-layer functionality, so the spec-first and minimal-changes-after-approval rules put it in a follow-up rather than a review-feedback commit [concurrency-20261106T173538-jay-flowers].

A deferred-risk note should name the concurrency the lock **does not** cover, identify the check-to-write window and every affected write leg, and record the candidate serialization point in the design rather than only in the review thread [concurrency-20261106T173541-jay-flowers, concurrency-20261106T173544-jay-flowers]. For supersession, that means naming concurrent in-process MCP calls, not separate processes, and tracking the follow-up in an issue that covers both the store and the markdown backup [concurrency-20261106T173538-jay-flowers, concurrency-20261106T173544-jay-flowers].

Prefer a store-level compare-and-swap over a per-target in-process mutex: it needs no lock registry and covers writers the mutex cannot see [concurrency-20261106T173538-jay-flowers]. Because `superseded_by` lives in the properties JSON under design D1, the store fix needs a conditional update using `json_extract` or a schema change, plus a rows-affected check to tell whether the update won [concurrency-20261106T173538-jay-flowers, concurrency-20261106T173541-jay-flowers]. A store-only fix still leaves the markdown backup free to diverge; because re-ingestion restores only pages missing from the store, the stale markdown can silently become authoritative after `graph.db` is lost [concurrency-20261106T173538-jay-flowers].

## Guarding a SQLite JSON property with compare-and-swap

Check that an in-tree SQL precedent’s guards transfer to the new predicate: Dewey’s `GetPagesWithProperty` filters out null and empty-string properties before calling `json_extract` [concurrency-20261110T232728-jay-flowers]. SQLite, including the `modernc.org/sqlite` driver, propagates SQL `NULL` but raises a malformed-JSON error on an empty string, so `COALESCE` alone cannot treat empty strings as unclaimed [concurrency-20261110T232728-jay-flowers, concurrency-20261111T034048-jay-flowers]. If empty strings should count as unclaimed, include an explicit `OR properties = ''` branch; otherwise document and test them as fail-closed [concurrency-20261110T232728-jay-flowers].

In Dewey PR #188, `Store.ClaimSupersession` explicitly admits `properties IS NULL OR properties = ''` and lets malformed non-empty JSON abort the update [concurrency-20261111T034048-jay-flowers]. The update binds a `source_id` predicate alongside the value guard so it cannot stamp a concurrently replaced row, and writes only `properties` and `updated_at` in Unix milliseconds rather than writing back the whole row [concurrency-20261111T034048-jay-flowers].

On a zero-row update, re-read the row to distinguish an existing claim from an anomaly: a missing page, a non-learning source, a non-string recorded value, undecodable properties, or a value that still appears unclaimed must return an error rather than an empty winner [concurrency-20261111T034048-jay-flowers]. Use a comma-ok type assertion on the recorded value so a value of the wrong type cannot be reported as the winner [concurrency-20261111T034048-jay-flowers]. Seed a test with a JSON5 document containing a `\x` hex escape: SQLite accepts it but Go’s `encoding/json` rejects it, so the SQL guard can evaluate successfully even though the refusal re-read must fail closed [concurrency-20261111T034048-jay-flowers].

## Preserve the winner in lost-claim warnings

When compare-and-swap is authoritative, prefer letting the guarded write report a lost claim along with the recorded winner instead of adding a caller-side pre-check that returns a generic error [concurrency-20261110T234659-jay-flowers]. In the `serialize-supersession-writes` design, copying the plain-error validity guard from `markStaleUnverified` into a `superseded_by` pre-check would produce a generic store-leg failure instead of the required winner-naming `supersedes_warning` [concurrency-20261110T234659-jay-flowers].

If a fast-fail remains inside the same in-process lock that serializes writers, it detects the lost claim before the compare-and-swap refusal can be reached through the public API [concurrency-20261110T234652-jay-flowers]. Make the fast-fail carry the same winner information as the compare-and-swap refusal, or route both outcomes through a shared warning builder that includes it [concurrency-20261110T234652-jay-flowers, concurrency-20261110T234659-jay-flowers]. Verify the warning through the public API: store-level compare-and-swap tests can pass while the earlier return path still omits the winner [concurrency-20261110T234652-jay-flowers].

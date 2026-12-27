---
topic: concurrency-testing
tier: draft
compiled_at: 2026-12-27T23:27:31Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - concurrency-testing-20261111T000519-jay-flowers
  - concurrency-testing-20261111T000524-jay-flowers
  - concurrency-testing-20261111T034054-jay-flowers
  - concurrency-testing-20261111T034057-jay-flowers
---

# concurrency-testing

## Test the claim, not the schedule

A closed-channel start barrier releases concurrent `StoreLearning` calls, but it does not guarantee that every call finishes validation before the first supersession claim lands [concurrency-testing-20261111T000519-jay-flowers, concurrency-testing-20261111T000524-jay-flowers]. In dewey, `prepareTemporal` and `resolveSupersedesTarget` read the target’s `superseded_by` before writing, so a call that validates after the winning claim returns an “already superseded by” error without creating a successor page or returning a warning [concurrency-testing-20261111T000524-jay-flowers].

In `TestStoreLearning_ConcurrentSupersession`, the compare-and-swap makes the store-level invariant deterministic: exactly one claim lands and the target has exactly one `superseded_by` value [concurrency-testing-20261111T000519-jay-flowers, concurrency-testing-20261111T034057-jay-flowers]. Classify each call as the warning-free winner, a write-phase loser with the exact lost-claim warning naming the winner, or a validation loser with the “already superseded by” error [concurrency-testing-20261111T000524-jay-flowers, concurrency-testing-20261111T034057-jay-flowers]. Derive expected page and file counts from the observed outcome counts rather than assuming every loser wrote a successor page [concurrency-testing-20261111T034057-jay-flowers]. If the test needs to assert that every loser returns a warning, add a synchronization point that holds all claims until every call has passed validation [concurrency-testing-20261111T000519-jay-flowers, concurrency-testing-20261111T000524-jay-flowers].

## Use a dependency hook to target a race window

To test a competing write between validation and persistence, hook a collaborator invoked inside that window instead of relying on goroutine timing or sleeps [concurrency-testing-20261111T034054-jay-flowers]. In `StoreLearning`, embedding runs after supersession validation and before the store write, so a `hookEmbedder` can invoke `onBatch` from inside `EmbedBatch` to land a competing claim at that exact point [concurrency-testing-20261111T034054-jay-flowers]. Make the competing write through the production guarded path, such as `Store.ClaimSupersession`, so the test observes the same state a real concurrent writer would leave [concurrency-testing-20261111T034054-jay-flowers].

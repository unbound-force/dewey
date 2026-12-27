---
topic: go-testing
tier: draft
compiled_at: 2026-12-27T23:32:40Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - go-testing-20261102T221804-jay-flowers
  - go-testing-20261111T011030-jay-flowers
  - go-testing-20261111T020811-jay-flowers
  - go-testing-20261111T201326-jay-flowers
  - go-testing-20261111T201354-jay-flowers
  - go-testing-20261119T044130-jay-flowers
  - go-testing-20261130T000841-jay-flowers
  - go-testing-20261130T014715-jay-flowers
---

# go-testing

## Retry timing and cancellation

Stubbing a retry client's `waitFn` keeps tests from sleeping, but it also bypasses the real wait behavior and leaves the delay arguments unchecked unless the stub records them [go-testing-20261102T221804-jay-flowers]. Assert that the delays passed to the stub honor `Retry-After`, stay within the expected backoff jitter bounds, and respect the delay cap [go-testing-20261102T221804-jay-flowers]. Test the real wait function directly by canceling the context during the wait and checking that it promptly returns the context error [go-testing-20261102T221804-jay-flowers].

In dewey spec 017 iteration 2, replacing `waitFn` in every test left `openaicompat.Wait` and the exponential-backoff path of `RetryDelay` without direct coverage; the tests exercised the FR-013 cancellation contract only on the request leg [go-testing-20261102T221804-jay-flowers].

## Candidate sets that cannot silently shrink

A test that derives its candidates by scanning source text with a regex can keep passing after a registration refactor: a check for zero matches does not catch a scan that still finds some registrations but misses others [go-testing-20261111T011030-jay-flowers]. Prefer an exported slice or map that the test can import, and assert its size; if a source scan is necessary, fail when the match count differs from a known expected count [go-testing-20261111T011030-jay-flowers].

## Frontmatter parsing and round-trip fidelity

When extracting a frontmatter splitter, keep BOM stripping ahead of the leading-delimiter `HasPrefix` check: the old `SplitN` parser accepted BOM-prefixed files by accident, while the stricter check rejects them unless `TrimPrefix("\ufeff")` runs first [go-testing-20261111T020811-jay-flowers]. Test the two operations together: a BOM-prefixed file with frontmatter must parse, and a BOM-prefixed file without frontmatter must return an error [go-testing-20261111T020811-jay-flowers]. This dependency surfaced in dewey PR #187's `splitFrontmatter` extraction, which serves both the curator gate's definition check and learning re-ingestion [go-testing-20261111T020811-jay-flowers].

To black-box test a guard that refuses lossy writes, supply input that parses successfully but loses data when the production serializer's output is reparsed [go-testing-20261130T000841-jay-flowers]. With gopkg.in/yaml.v3, a quoted entry such as `  - "auth: x"` in a sources list parses as a string, but an emitter that drops the quotes produces `  - auth: x`, which reparses as a mapping [go-testing-20261130T000841-jay-flowers]. If the parser retains only items that pass `r.(string)`, the entry disappears and the round-trip guard must refuse the write [go-testing-20261130T000841-jay-flowers].

## Guard helpers under recording test doubles

A `testing.TB` double that records `Errorf` and `Fatalf` diagnostics lets tests check guard helpers against intentionally malformed fixtures, but its `Fatalf` records and returns instead of stopping execution through `FailNow` and `Goexit` [go-testing-20261111T201326-jay-flowers, go-testing-20261111T201354-jay-flowers]. Follow each `Fatalf` with an explicit return in helpers shared with the recorder so a failed guard cannot fall through to code that assumes valid input [go-testing-20261111T201326-jay-flowers, go-testing-20261111T201354-jay-flowers].

In dewey PR #195's `cli_test.go`, `curatorFrontmatter` returned explicitly after fatal diagnostics, but `yamlMappingPairs` initially recorded the error for a missing mapping and then panicked while iterating a nil `*yaml.Node`'s `Content` [go-testing-20261111T201326-jay-flowers, go-testing-20261111T201354-jay-flowers]. Valid YAML alone was not enough for the doctored fixtures: until the helper was hardened, they had to retain every required mapping key, including `tools:`, `permission:`, and `permission.bash:`, leaving those missing-key paths untested [go-testing-20261111T201326-jay-flowers, go-testing-20261111T201354-jay-flowers].

## Deterministic filesystem and database failures

For a fail-closed directory-scan test, put a regular file where the directory should be so `os.ReadDir` fails with `ENOTDIR`, exercising the scan-error path rather than the `IsNotExist` path [go-testing-20261119T044130-jay-flowers]. For a per-file read failure, use a dangling symlink with a `.md` name: `os.ReadDir` still lists it, but `os.ReadFile` fails with `ENOENT` [go-testing-20261119T044130-jay-flowers]. Prefer these fixtures to `chmod 000`, which does not reliably prevent reads on macOS [go-testing-20261119T044130-jay-flowers].

To exercise warn-and-continue behavior on a page deletion without mocking the store, install a scoped SQLite `BEFORE DELETE` trigger through `store.DB().Exec` and use `SELECT RAISE(ABORT, ...)` only when `OLD.name` matches the chosen page [go-testing-20261119T044130-jay-flowers]. The trigger aborts before the row is removed, so the cascade never runs [go-testing-20261119T044130-jay-flowers]. Use the name ordering of `ListPagesBySource` to control when the failing deletion is attempted, and register the trigger-drop defer after the store-close defer so cleanup drops the trigger while the database is still open [go-testing-20261119T044130-jay-flowers]. SQLite has no `SELECT` trigger, and closing the database prevents follow-up assertions, so a short page-listing error guard can remain a documented coverage gap when neither technique is suitable [go-testing-20261119T044130-jay-flowers].

## Partial progress when a pipeline is canceled

To test cancellation during an external call, wrap the existing fake runner and have it cancel the run's context on a chosen invocation, then return the cancellation error as a killed process would [go-testing-20261130T014715-jay-flowers]. Dewey's `cancellingGH` embeds `*fakeGH`, cancels on the second `gh pr create`, and returns `context.Canceled` with exit code -1 [go-testing-20261130T014715-jay-flowers].

Check three outcomes: the returned error reports the number of finished units, the durable artifact has status `incomplete` and records exactly the completed units and touched branches, and the artifact directory contains no leftover temporary files [go-testing-20261130T014715-jay-flowers]. Pair this with a between-units test that cancels inside the per-unit completion hook and counts external create calls to verify the next unit never starts [go-testing-20261130T014715-jay-flowers].

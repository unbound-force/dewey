---
topic: testing
tier: draft
compiled_at: 2026-12-28T08:57:26Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - testing-20261104T164829-jay-flowers
  - testing-20261105T165158-jay-flowers
  - testing-20261203T172337-jay-flowers
  - testing-20261203T172339-jay-flowers
  - testing-20261204T153832-jay-flowers
---

# testing

## Preserve coverage when reconciling branches

When rebasing or reconciling a feature branch over a union base, audit test deletions by the behavior each test protects, not by the block or helper it shares [testing-20261104T164829-jay-flowers]. For every deleted test, grep the working tree for the behavior it asserted; if the behavior still exists or a spec still requires it, keep, move, or explicitly replace the test [testing-20261104T164829-jay-flowers].

In Dewey’s `opsx/dewey-distill` change, deleting the 017 FR-015 test block removed coverage for curate’s prompt-mode `unavailable_reason`, which was still emitted at `tools/curate.go:231`, and masked a contract regression in compile, which no longer emitted the field at all [testing-20261104T164829-jay-flowers]. The deletion also swept up tests for unchanged embedding-side doctor behavior simply because they shared the `newGatewayDoctorVault` helper with tests that legitimately needed to change [testing-20261104T164829-jay-flowers].

## Guard subprocess tests in short mode

Dewey’s `go.md` TC-011 [SHOULD] calls for a top-of-function `if testing.Short() { t.Skip(...) }` guard in tests that spawn subprocesses, whether directly or through the code under test; see `artifacts/import_closure_test.go:22` for precedent [testing-20261105T165158-jay-flowers]. Keep the `exec.LookPath` availability skip as well: whether a tool is installed is separate from whether short mode should run it [testing-20261105T165158-jay-flowers].

Put the short-mode guard before any assertion that can shell out, not just before explicit subprocess setup [testing-20261105T165158-jay-flowers]. In PR #156’s `TestProductionAsOfResolver`, even the non-repository error path invokes `git rev-parse --show-toplevel` through `productionAsOfResolver`, so guarding only the `git init` setup is too late [testing-20261105T165158-jay-flowers]. CI runs `go test -race -count=1 ./...` without `-short`, so the guard does not skip coverage in CI [testing-20261105T165158-jay-flowers].

## Test what judge prompts must exclude

When a judge must be blind to some context, assert that the forbidden context is absent as well as checking that the intended inputs are present [testing-20261203T172337-jay-flowers]. In Dewey’s citation audit (#357), `TestAuditCitations` checks that the rendered prompt contains the sentence and its bracket-cited learnings, but not the base-article text or uncited learning IDs [testing-20261203T172337-jay-flowers]. A prompt that leaks the full article can still pass the presence checks; the absence checks make that leak a test failure [testing-20261203T172337-jay-flowers].

## Exercise UTF-8 truncation at a mid-rune boundary

To test byte-limited UTF-8 truncation, use an ASCII prefix followed by a multibyte run and place the byte limit inside a rune, so the test exercises the code that backs up to a valid boundary [testing-20261203T172339-jay-flowers]. In Dewey’s `tools/distill_audit_test.go` (#357), `TestTruncateUTF8` and `TestBuildAuditPrompt_BoundsAndMissingLearnings` illustrate the pattern with a 12001-byte `x` prefix followed by a run of `é`, checking both the exact byte count after backing up and `utf8.ValidString` on the result [testing-20261203T172339-jay-flowers]. An ASCII-only fixture can pass even if the rune-safety loop is deleted [testing-20261203T172339-jay-flowers].

## Recheck validation branch reachability

After adding an exact-count check to a validation ladder, rederive which later branches are reachable and remove or explicitly document any dead checks [testing-20261204T153832-jay-flowers]. In Dewey’s `parseAuditVerdicts` (PR #368), rejecting `len(got) != n` made the final missing-entry check unreachable: `n` in-range, duplicate-free results must fill all `n` slots [testing-20261204T153832-jay-flowers]. A test named for the missing-entry branch can still pass because the earlier count check rejects its input, so a passing test does not establish that the intended branch ran [testing-20261204T153832-jay-flowers].

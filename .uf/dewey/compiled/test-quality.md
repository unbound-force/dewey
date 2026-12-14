---
topic: test-quality
tier: draft
compiled_at: 2026-12-14T08:28:38Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-quality-20261104T173154-jay-flowers
  - test-quality-20261105T141110-jay-flowers
  - test-quality-20261105T160415-jay-flowers
  - test-quality-20261105T160417-jay-flowers
  - test-quality-20261105T162537-jay-flowers
  - test-quality-20261105T162539-jay-flowers
  - test-quality-20261105T162545-jay-flowers
  - test-quality-20261105T163337-jay-flowers
  - test-quality-20261105T163340-jay-flowers
  - test-quality-20261105T163342-jay-flowers
  - test-quality-20261105T164522-jay-flowers
  - test-quality-20261105T165200-jay-flowers
  - test-quality-20261105T180337-jay-flowers
  - test-quality-20261105T180343-jay-flowers
  - test-quality-20261105T180344-jay-flowers
---

# test-quality

## Test the producer–consumer seam

When a writer changes its serialization format, generate the reader’s fixture with the real writer or exercise the full write-to-read pipeline, rather than relying only on hand-written fixtures on either side [test-quality-20261104T173154-jay-flowers, test-quality-20261105T164522-jay-flowers]. In dewey PR #145, a `yaml.v3` round-trip on the writer side did not test the custom line-scanning reader, and lint’s `unquoteScalar` path had no test that consumed the quoted frontmatter curate actually rendered with `%q` [test-quality-20261104T173154-jay-flowers].

For persistence and restore, write through the production handler, open a fresh store so the restore routine cannot skip an existing page, then restore through the production reader and assert the recovered values, including list contents and order [test-quality-20261105T164522-jay-flowers]. In dewey PR #156, separate writer and reader tests could both pass if a field were added only to the writer: the hand-crafted reader fixture would stay unchanged while the real store-to-restore path silently dropped the field [test-quality-20261105T164522-jay-flowers].

## Make each rejection branch observable

Seed the state that makes each named negative case reach its intended branch: in a guard like `if p == nil || p.SourceID != want`, a missing page short-circuits the source check, so a case labeled “non-learning target” against an empty store tests only “not found” [test-quality-20261105T141110-jay-flowers, test-quality-20261105T160415-jay-flowers, test-quality-20261105T160417-jay-flowers]. In dewey PR #156, passing `Supersedes: "README"` against the empty store left the target missing; inserting a page under `learning/` with `SourceID` set to `"disk"` made the source rejection reachable without breaking the shared zero-learning-pages assertion, because `ListLearningPages` filters to learning sources [test-quality-20261105T141110-jay-flowers, test-quality-20261105T160415-jay-flowers].

Give distinct rejection modes distinct diagnostics, such as “not found” and “is not a stored learning,” so the test can assert why the input failed [test-quality-20261105T160417-jay-flowers]. Also assert that the seeded target remains unchanged, and verify the branch test by temporarily deleting the condition it claims to cover and confirming that the test fails [test-quality-20261105T160415-jay-flowers, test-quality-20261105T160417-jay-flowers].

## Assert the caller-visible contract

For a “keep the write, report the warning” path, drive the public handler through the partial failure and verify that the write remains and that the exact response key is present with the expected warning value [test-quality-20261105T162537-jay-flowers, test-quality-20261105T162539-jay-flowers, test-quality-20261105T162545-jay-flowers]. In dewey PR #156, tests of `linkSuperseded` and an assertion that `supersedes_warning` was absent on success did not catch removal of the handler’s result assignment; a `resultString`-style accessor that fails on a missing key makes a rename or deletion fail the test directly [test-quality-20261105T162539-jay-flowers, test-quality-20261105T162545-jay-flowers]. To force that warning deterministically, replace the target’s markdown backup with content that has no frontmatter, or induce an `UpdatePage` failure; corrupting the target’s properties JSON does not work because the helper ignores the unmarshal error and rebuilds the properties map [test-quality-20261105T162537-jay-flowers, test-quality-20261105T162545-jay-flowers].

For fields written to several surfaces, enumerate those surfaces and assert the concrete values on each in the write-path integration test [test-quality-20261105T163337-jay-flowers, test-quality-20261105T163342-jay-flowers]. For dewey’s `StoreLearning`, that means checking the MCP result map, the stored page’s properties JSON, and the markdown backup’s YAML frontmatter; for a decoded list such as `evidence`, compare the element values in order rather than checking only the length, as required by `TC-009` [test-quality-20261105T163337-jay-flowers, test-quality-20261105T163340-jay-flowers, test-quality-20261105T163342-jay-flowers, test-quality-20261105T164522-jay-flowers]. In PR #156, the write-path test checked only the evidence count in properties and omitted evidence from the result and frontmatter assertions, even though the re-ingest test checked an element value; that hand-crafted restore fixture bypassed `StoreLearning` and could not verify what the handler wrote [test-quality-20261105T163337-jay-flowers, test-quality-20261105T163340-jay-flowers, test-quality-20261105T163342-jay-flowers].

## Keep handler tests hermetic

When a constructor gains an environment-dependent production default, revisit existing tests that use it: they can stay green while beginning to spawn subprocesses or depend on the runner’s environment [test-quality-20261105T180337-jay-flowers]. In dewey PR #156, the new default in `NewLearning` could run Git during `StoreLearning`, and a `TMPDIR` inside a work tree could change the resolved `as_of` value; supplying a fixed resolver or `nil` via `WithAsOfResolver` kept handler tests subprocess-free and left real Git calls to the dedicated resolver test [test-quality-20261105T180337-jay-flowers, test-quality-20261105T180343-jay-flowers].

In unbound-force Go repositories, put the `testing.Short()` skip guard first in subprocess-spawning tests (`TC-011`); an early error-path assertion can already invoke the subprocess before the setup that visibly needs it [test-quality-20261105T165200-jay-flowers]. In the dedicated Git resolver test, also skip when `exec.LookPath` cannot find Git [test-quality-20261105T180343-jay-flowers]. Do not assume `t.TempDir()` is outside a Git work tree: `git rev-parse --show-toplevel` searches parent directories, so skip a negative repository assertion with a diagnostic if the runner’s temp-directory placement invalidates its premise [test-quality-20261105T180344-jay-flowers].

---
topic: test-quality
tier: draft
compiled_at: 2026-12-28T08:56:27Z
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
  - test-quality-20261102T212730-jay-flowers
  - test-quality-20261102T212733-jay-flowers
  - test-quality-20261102T231436-jay-flowers
  - test-quality-20261103T181023-jay-flowers
  - test-quality-20261103T183448-jay-flowers
  - test-quality-20261103T184303-jay-flowers
  - test-quality-20261103T184305-jay-flowers
  - test-quality-20261103T184312-jay-flowers
  - test-quality-20261103T185324-jay-flowers
  - test-quality-20261103T185326-jay-flowers
  - test-quality-20261103T185332-jay-flowers
  - test-quality-20261103T203143-jay-flowers
  - test-quality-20261107T155651-jay-flowers
  - test-quality-20261107T160005-jay-flowers
  - test-quality-20261107T162525-jay-flowers
  - test-quality-20261107T162526-jay-flowers
  - test-quality-20261107T163417-jay-flowers
  - test-quality-20261107T164543-jay-flowers
  - test-quality-20261107T164716-jay-flowers
  - test-quality-20261107T165140-jay-flowers
  - test-quality-20261107T165950-jay-flowers
  - test-quality-20261107T165953-jay-flowers
  - test-quality-20261107T170649-jay-flowers
  - test-quality-20261107T172625-jay-flowers
  - test-quality-20261107T172626-jay-flowers
  - test-quality-20261107T172628-jay-flowers
  - test-quality-20261107T174735-jay-flowers
  - test-quality-20261107T174743-jay-flowers
  - test-quality-20261107T190949-jay-flowers
  - test-quality-20261107T204622-jay-flowers
  - test-quality-20261108T233355-jay-flowers
  - test-quality-20261109T000419-jay-flowers
  - test-quality-20261109T000420-jay-flowers
  - test-quality-20261109T010609-jay-flowers
  - test-quality-20261109T010611-jay-flowers
  - test-quality-20261109T014917-jay-flowers
  - test-quality-20261109T014918-jay-flowers
  - test-quality-20261109T014920-jay-flowers
  - test-quality-20261109T020325-jay-flowers
  - test-quality-20261109T020337-jay-flowers
---

# test-quality

## Test the producer–consumer seam

When a writer changes its serialization format, generate the reader’s fixture with the real writer or exercise the full write-to-read pipeline, rather than relying only on hand-written fixtures on either side [test-quality-20261104T173154-jay-flowers, test-quality-20261105T164522-jay-flowers]. In dewey PR #145, a `yaml.v3` round-trip on the writer side did not test the custom line-scanning reader, and lint’s `unquoteScalar` path had no test that consumed the quoted frontmatter curate actually rendered with `%q` [test-quality-20261104T173154-jay-flowers].

For persistence and restore, write through the production handler, open a fresh store so the restore routine cannot skip an existing page, then restore through the production reader and assert the recovered values, including list contents and order [test-quality-20261105T164522-jay-flowers]. In dewey PR #156, separate writer and reader tests could both pass if a field were added only to the writer: the hand-crafted reader fixture would stay unchanged while the real store-to-restore path silently dropped the field [test-quality-20261105T164522-jay-flowers].

Use the real producer to generate test input, but derive the expected value independently: if the test and production code call the same transformation helper, a bug in that helper can change both sides of the assertion [test-quality-20261107T172625-jay-flowers, test-quality-20261107T172626-jay-flowers, test-quality-20261107T172628-jay-flowers]. In dewey PR #156, `TestProductionAsOfResolver` used `gitOutput` to compute the expected SHA even though the resolver calls the same helper, so removing whitespace trimming could leave a trailing newline in the stored `as_of` value without failing the test [test-quality-20261107T172625-jay-flowers, test-quality-20261107T172626-jay-flowers, test-quality-20261107T172628-jay-flowers]. Use a pinned expectation or invoke Git directly with `exec.Command` and trim its output in the test [test-quality-20261107T172625-jay-flowers, test-quality-20261107T172626-jay-flowers, test-quality-20261107T172628-jay-flowers].

## Make each rejection branch observable

Seed the state that makes each named negative case reach its intended branch: in a guard like `if p == nil || p.SourceID != want`, a missing page short-circuits the source check, so a case labeled “non-learning target” against an empty store tests only “not found” [test-quality-20261105T141110-jay-flowers, test-quality-20261105T160415-jay-flowers, test-quality-20261105T160417-jay-flowers]. In dewey PR #156, passing `Supersedes: "README"` against the empty store left the target missing; inserting a page under `learning/` with `SourceID` set to `"disk"` made the source rejection reachable without breaking the shared zero-learning-pages assertion, because `ListLearningPages` filters to learning sources [test-quality-20261105T141110-jay-flowers, test-quality-20261105T160415-jay-flowers].

Give distinct rejection modes distinct diagnostics, such as “not found” and “is not a stored learning,” so the test can assert why the input failed [test-quality-20261105T160417-jay-flowers]. Also assert that the seeded target remains unchanged, and verify the branch test by temporarily deleting the condition it claims to cover and confirming that the test fails [test-quality-20261105T160415-jay-flowers, test-quality-20261105T160417-jay-flowers].

Mirror the assertion depth of sibling provider suites: give each error-table row a `wantErr` or `wantWord` substring that distinguishes its expected failure rather than just asserting a non-nil error [test-quality-20261103T184303-jay-flowers, test-quality-20261103T184305-jay-flowers, test-quality-20261103T184312-jay-flowers]. In dewey PR #144, the embedding ordering tests pinned per-case diagnostics while the synthesis empty-content test did not, missing the `TC-009` requirement for concrete assertions on observable behavior [test-quality-20261103T184303-jay-flowers, test-quality-20261103T184305-jay-flowers, test-quality-20261103T184312-jay-flowers]. Prefer a stable phrase, such as the relevant configuration field or environment-variable name, over full-message equality unless the full format is part of the contract [test-quality-20261103T184303-jay-flowers, test-quality-20261103T184312-jay-flowers].

Choose fault injection that can produce the required sequence of outcomes: closing a SQLite store fails every query, so it cannot produce an exact-lookup miss followed by a prefixed-lookup error in `findStorePage` [test-quality-20261107T165140-jay-flowers]. If the unreachable guard mirrors one already tested, document the uniform-failure limitation at the test rather than adding a production interface solely to improve branch coverage [test-quality-20261107T165140-jay-flowers].

## Assert the caller-visible contract

For a “keep the write, report the warning” path, drive the public handler through the partial failure and verify that the write remains and that the exact response key is present with the expected warning value [test-quality-20261105T162537-jay-flowers, test-quality-20261105T162539-jay-flowers, test-quality-20261105T162545-jay-flowers]. In dewey PR #156, tests of `linkSuperseded` and an assertion that `supersedes_warning` was absent on success did not catch removal of the handler’s result assignment; a `resultString`-style accessor that fails on a missing key makes a rename or deletion fail the test directly [test-quality-20261105T162539-jay-flowers, test-quality-20261105T162545-jay-flowers]. To force that warning deterministically, replace the target’s markdown backup with content that has no frontmatter, or induce an `UpdatePage` failure; corrupting the target’s properties JSON does not work because the helper ignores the unmarshal error and rebuilds the properties map [test-quality-20261105T162537-jay-flowers, test-quality-20261105T162545-jay-flowers].

For fields written to several surfaces, enumerate those surfaces and assert the concrete values on each in the write-path integration test [test-quality-20261105T163337-jay-flowers, test-quality-20261105T163342-jay-flowers]. For dewey’s `StoreLearning`, that means checking the MCP result map, the stored page’s properties JSON, and the markdown backup’s YAML frontmatter; for a decoded list such as `evidence`, compare the element values in order rather than checking only the length, as required by `TC-009` [test-quality-20261105T163337-jay-flowers, test-quality-20261105T163340-jay-flowers, test-quality-20261105T163342-jay-flowers, test-quality-20261105T164522-jay-flowers]. In PR #156, the write-path test checked only the evidence count in properties and omitted evidence from the result and frontmatter assertions, even though the re-ingest test checked an element value; that hand-crafted restore fixture bypassed `StoreLearning` and could not verify what the handler wrote [test-quality-20261105T163337-jay-flowers, test-quality-20261105T163340-jay-flowers, test-quality-20261105T163342-jay-flowers].

On a multi-sink write failure, read back every sink and assert its exact post-failure state; an error or a fixed count alone cannot distinguish rollback, partial mutation, and writes that went too far [test-quality-20261109T000419-jay-flowers, test-quality-20261109T010609-jay-flowers, test-quality-20261109T010611-jay-flowers]. In dewey’s lint anchor fix, a backup without YAML frontmatter can fail after `markStaleUnverified` has marked the store row `validity:stale-unverified`, leaving the backup unchanged and the learning excluded from `fixed.anchor_drift` [test-quality-20261109T010609-jay-flowers, test-quality-20261109T010611-jay-flowers]. Reuse the happy-path readback helpers and document that the test deliberately pins the divergence [test-quality-20261109T010611-jay-flowers].

For CLI checks that print a failure marker and return before a shared success line, assert both that `FAIL` appears and that `PASS` does not; removing the return otherwise leaves a presence-only assertion green [test-quality-20261107T204622-jay-flowers].

When a new return value controls a downstream decision, assert it directly in the unit scenarios that already exercise it [test-quality-20261107T190949-jay-flowers]. For `SearchIndex.Search`, check the exact-match count by query form: it gates the store merge in `FullTextSearch` and separates exact hits from fill hits, and an integration test may report a bad count only as a downstream ordering failure [test-quality-20261107T190949-jay-flowers].

## Keep handler tests hermetic

When a constructor gains an environment-dependent production default, revisit existing tests that use it: they can stay green while beginning to spawn subprocesses or depend on the runner’s environment [test-quality-20261105T180337-jay-flowers]. In dewey PR #156, the new default in `NewLearning` could run Git during `StoreLearning`, and a `TMPDIR` inside a work tree could change the resolved `as_of` value; supplying a fixed resolver or `nil` via `WithAsOfResolver` kept handler tests subprocess-free and left real Git calls to the dedicated resolver test [test-quality-20261105T180337-jay-flowers, test-quality-20261105T180343-jay-flowers].

Another option is to leave the constructor’s resolver nil and wire the production resolver explicitly at the serving call site; an empty-path shortcut protects only tests that actually pass an empty path [test-quality-20261107T162526-jay-flowers].

In unbound-force Go repositories, put the `testing.Short()` skip guard first in subprocess-spawning tests (`TC-011`); an early error-path assertion can already invoke the subprocess before the setup that visibly needs it [test-quality-20261105T165200-jay-flowers]. In the dedicated Git resolver test, also skip when `exec.LookPath` cannot find Git [test-quality-20261105T180343-jay-flowers]. Do not assume `t.TempDir()` is outside a Git work tree: `git rev-parse --show-toplevel` searches parent directories, so skip a negative repository assertion with a diagnostic if the runner’s temp-directory placement invalidates its premise [test-quality-20261105T180344-jay-flowers].

Run the tool-availability guard before any assertion that invokes the subprocess, including expected-error assertions: otherwise a missing executable can make the test pass for the wrong reason [test-quality-20261107T162525-jay-flowers].

## Audit coverage against the requirement

Before checking off a test task in `tasks.md`, map each clause and each named capability to a concrete test that asserts it; a green suite or a healthy test count is not evidence that every clause was verified [test-quality-20261102T212730-jay-flowers, test-quality-20261103T181023-jay-flowers]. In dewey spec 017, T035 had embedding doctor tests but no synthesis counterpart, and T011 was marked complete even though the no-op wait seam discarded exponential-backoff delays and the cancellation test exercised a pre-request transport failure rather than cancellation during a wait [test-quality-20261102T212730-jay-flowers, test-quality-20261103T181023-jay-flowers]. Compare delivered test names with the enumerated capabilities and trace new exported helpers to their call sites: `llm.HasAPIKeyField` was called only by the untested synthesis doctor branch in `cli.go` [test-quality-20261102T212730-jay-flowers].

Distinguish a missing test from a coverage attribution artifact: package-local coverage without `-coverpkg` can report 0% for an exported helper whose branches are exercised only by tests in a consuming package [test-quality-20261103T203143-jay-flowers]. For helpers such as dewey’s `UnavailableReasonOf`, add a small defining-package test or document the attribution limitation where the coverage report is read [test-quality-20261103T203143-jay-flowers].

## Test HTTP policies without relying on timing or network topology

Inject the retry wait so tests run without sleeping, but record its delay arguments and assert the requested `Retry-After` delay or the inclusive per-attempt jitter bounds for exponential backoff, clamped at the maximum delay [test-quality-20261102T212733-jay-flowers, test-quality-20261102T231436-jay-flowers]. Test cancellation during the wait itself, not a transport error that occurs before the wait is reached [test-quality-20261103T181023-jay-flowers].

Expire the probe cache by moving its timestamp under the client mutex instead of sleeping past the TTL, and keep unavailability tests fast with a refused loopback endpoint or a TEST-NET endpoint bounded by the probe timeout [test-quality-20261102T212733-jay-flowers]. Blank credential environment variables with `t.Setenv` where they could change expectations, and use loopback stub endpoints to keep cleartext-credential warnings deterministic [test-quality-20261102T212733-jay-flowers].

Derive timeout and cache assertions from the requirements, not just the fields visible on the constructed client: dewey’s FR-025 specifies embedding, synthesis, and probe timeouts of 30s, 300s, and one second, respectively, while FR-014 specifies a thirty-second availability cache TTL [test-quality-20261103T185324-jay-flowers, test-quality-20261103T185326-jay-flowers, test-quality-20261103T185332-jay-flowers]. Assert package-level constants against literal expectations; using the same constant only to arrange a fixture does not pin its value [test-quality-20261103T185332-jay-flowers]. In particular, `probeTimeout` is applied through `context.WithTimeout` while `Available()` holds the write mutex, so the capability client’s timeout assertions do not check the shorter bound that protects concurrent callers [test-quality-20261103T185324-jay-flowers, test-quality-20261103T185326-jay-flowers]. A literal assertion pins the configured duration without flaky timing checks, but does not by itself prove the probe still applies the deadline [test-quality-20261103T185324-jay-flowers, test-quality-20261103T185326-jay-flowers].

For redirect-policy tests, enumerate scenarios from the authorization requirement rather than relying on a simple cross-domain redirect to represent all URL changes [test-quality-20261103T183448-jay-flowers]. Use a stub `http.RoundTripper` to return synthetic redirect locations and inspect the redirected request without DNS or network access, covering cases such as a subdomain redirect and a same-host HTTPS-to-HTTP downgrade that ordinary HTTP loopback fixtures do not model [test-quality-20261103T183448-jay-flowers]. Where the application sets an explicit `http.Client.CheckRedirect`, test that policy function directly as well [test-quality-20261103T183448-jay-flowers].

## Build fixtures that distinguish competing behaviors

For an ordered lookup chain, make the tiers compete for the same requested key and assert the winner; isolated hits prove reachability but not precedence [test-quality-20261107T160005-jay-flowers, test-quality-20261107T164543-jay-flowers]. Enumerate the precedence pairs, including exact versus prefixed matches: a fixture that proves compiled wins over learning does not prove that an exact match beats either prefix [test-quality-20261107T160005-jay-flowers, test-quality-20261107T164543-jay-flowers].

For two-pass search, give the second pass strictly more candidates than the remaining slots and assert the exact total and that exact hits come first; a primary pass that fills the limit or a secondary pass with slack cannot catch a broken fill cap [test-quality-20261107T155651-jay-flowers, test-quality-20261107T163417-jay-flowers]. Check which path a neighboring merge test actually reaches before crediting it with coverage of the fill cap [test-quality-20261107T163417-jay-flowers]. Build fixtures with ordered slices when insertion order determines posting-list order, rather than iterating over a Go map; if the final candidate is intentionally nondeterministic, assert the count and guaranteed order without pinning its identity [test-quality-20261107T163417-jay-flowers, test-quality-20261107T170649-jay-flowers].

For query rewriting, include a mixed compound-and-plain query and a decoy that matches every expanded component but lacks the plain term; assert that the decoy is excluded so the test catches a dropped constraint [test-quality-20261107T164716-jay-flowers]. For a split-and-filter threshold, cover all, none, and some elements qualifying: dewey’s `splitCompound("x-kb")` keeps only `kb`, exposing the broadening that all-pass and none-pass fixtures miss [test-quality-20261107T165950-jay-flowers, test-quality-20261107T165953-jay-flowers].

For over-fetch-and-rerank pipelines, set the limit below the number of matches and assert displacement, not just ordering [test-quality-20261108T233355-jay-flowers]. In dewey PR #160, `TestSemanticSearch_ValidityRanking` uses `Limit:1` and expects a lower-raw-similarity page to displace the superseded raw nearest match, proving that candidate fetching happened before validity reranking [test-quality-20261108T233355-jay-flowers].

When a count cap applies before trimming or deduplication, choose an over-limit fixture that would fall below the cap after the transformation [test-quality-20261107T174735-jay-flowers, test-quality-20261107T174743-jay-flowers]. In dewey PR #156, 51 identical evidence entries distinguish `normalizeEvidence`’s raw 50-entry cap from a cap enforced after deduplication, whereas 51 distinct entries fail either way [test-quality-20261107T174735-jay-flowers, test-quality-20261107T174743-jay-flowers]. Verify the check order against the code and spec before accepting a fixture change that might remove that distinction [test-quality-20261107T174735-jay-flowers, test-quality-20261107T174743-jay-flowers].

## Test the unit of aggregation

When a contract counts results per entity rather than per item, give at least one entity multiple qualifying items; one item per entity makes the correct and incorrect totals identical [test-quality-20261109T000420-jay-flowers, test-quality-20261109T014917-jay-flowers, test-quality-20261109T014918-jay-flowers, test-quality-20261109T014920-jay-flowers, test-quality-20261109T020325-jay-flowers, test-quality-20261109T020337-jay-flowers]. For dewey’s `fixAnchorDrift`, give one learning two drifted paths and assert both `summary.anchor_drift == 2` and `fixed.anchor_drift == 1`; the raw count proves the fixture exercised deduplication, while the fix count proves it reports learnings marked rather than findings processed [test-quality-20261109T014917-jay-flowers, test-quality-20261109T014918-jay-flowers, test-quality-20261109T014920-jay-flowers].

Similarly, give a learning with an unknown `as_of` pin two same-repo evidence paths and assert exactly one `anchor_missing` finding for that learning; the original single-path fixture in dewey PR #159 could not distinguish per-learning from per-path reporting [test-quality-20261109T020325-jay-flowers, test-quality-20261109T020337-jay-flowers].

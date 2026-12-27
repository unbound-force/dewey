---
topic: test-coverage
tier: draft
compiled_at: 2026-12-27T23:40:27Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-coverage-20261101T183016-jay-flowers
  - test-coverage-20261102T031600-jay-flowers
  - test-coverage-20261105T160419-jay-flowers
  - test-coverage-20261105T162548-jay-flowers
  - test-coverage-20261103T185329-jay-flowers
  - test-coverage-20261107T163415-jay-flowers
  - test-coverage-20261107T164018-jay-flowers
  - test-coverage-20261107T164541-jay-flowers
  - test-coverage-20261107T164713-jay-flowers
  - test-coverage-20261107T165130-jay-flowers
  - test-coverage-20261107T165951-jay-flowers
  - test-coverage-20261107T190427-jay-flowers
  - test-coverage-20261107T190947-jay-flowers
  - test-coverage-20261110T175845-jay-flowers
  - test-coverage-20261110T175846-jay-flowers
  - test-coverage-20261111T152121-jay-flowers
  - test-coverage-20261111T194158-jay-flowers
  - test-coverage-20261118T233946-jay-flowers
  - test-coverage-20261119T014355-jay-flowers
  - test-coverage-20261119T044805-jay-flowers
  - test-coverage-20261130T140208-jay-flowers
  - test-coverage-20261130T151149-jay-flowers
---

# test-coverage

## Trace each required behavior to a test

When a MUST clause enumerates several behaviors, map each item to a concrete test before approving coverage; tests for sibling items can make the requirement look fully covered, and review feedback that names only some items can inadvertently narrow coverage. [test-coverage-20261101T183016-jay-flowers] During delta-spec review, turn comma-separated and parenthetical lists in MUST clauses into checklists and compare each item with the tests. [test-coverage-20261101T183016-jay-flowers]

In dewey’s `mcp-internal-store-access` change, comparing the Unified Page Enumeration requirement with the test names revealed that `hasProperty` filtering over the merged set was untested, even though namespace and tag filtering had dedicated integration helpers in `server_test.go`. [test-coverage-20261101T183016-jay-flowers]

Before implementation, map every explicit GIVEN/WHEN/THEN scenario in the delta spec to a named test task; at review, compare the `#### Scenario:` headings against the task list and the implemented test names or doc comments. [test-coverage-20261118T233946-jay-flowers, test-coverage-20261119T014355-jay-flowers] In `learning-reingest-on-file-change`, the test tasks covered four of five new scenarios but missed the cheap path that should refresh a non-draft stored tier to draft without block work when the hash still matches. [test-coverage-20261118T233946-jay-flowers] For IBP-FR-001, the tasks covered happy-path stamping but omitted both the failed pass that must preserve the previous stamp and the serve-startup pass that must write a stamp. [test-coverage-20261119T014355-jay-flowers]

Enumerate every spec-mandated numeric bound and assert it where it lives, rather than testing only the values exposed by one seam. [test-coverage-20261103T185329-jay-flowers] In dewey PR #144, `TestClient_CapabilityTimeouts` pinned FR-025’s embedding and synthesis timeouts at 30s and 300s through the HTTP clients but omitted the package-level `probeTimeout` of 1s, which bounds the write-mutex hold in `Available()` and backs SC-004’s one-second actionable-error outcome. [test-coverage-20261103T185329-jay-flowers]

## Make refactors observable in existing tests

When a refactor replaces or generalizes a function, an existing test can keep passing against the new implementation even though its name, comments, and assertions still describe the old behavior. [test-coverage-20261102T031600-jay-flowers] Search the test files for references to the replaced behavior and its error strings, then update the names, comments, and assertions in the same change so the tests distinguish the new behavior from the old. [test-coverage-20261102T031600-jay-flowers]

In dewey PR #138, `TestFindBlocksByTag_StoreListError` still described the learning-only fallback after `storeLearningTagResults` became `storePagesTagResults`, and its `err != nil` assertion passed because both implementations failed on a closed store. [test-coverage-20261102T031600-jay-flowers] Rename the test to reflect the generalized scope and assert that the error includes the new wrapper text, “list store pages for tag search.” [test-coverage-20261102T031600-jay-flowers]

When an exported method adds a return value that gates downstream behavior, assert that value directly instead of discarding it and relying on a distant integration test. [test-coverage-20261107T190947-jay-flowers] In dewey PR #157, `SearchIndex.Search` returned a first-pass exact-match count that gated `FullTextSearch`’s store merge; assert one exact match for full and space-split query forms and zero for the truncated form so a bad count fails at the search contract rather than as a misleading store-merge limit failure. [test-coverage-20261107T190947-jay-flowers]

## Exercise each clause of a short-circuit guard

In a Go guard such as `if page == nil || page.SourceID != want`, an empty-store fixture triggers the nil check and never evaluates the source-ID check, regardless of what the test case is named. [test-coverage-20261105T160419-jay-flowers] In dewey PR #156, covering the second clause in `resolveSupersededTarget` required a non-nil page with a mismatched source ID. [test-coverage-20261105T160419-jay-flowers]

Review compound guards by mentally deleting one clause at a time and asking which test would fail. [test-coverage-20261105T160419-jay-flowers] Give each clause a fixture that lets evaluation reach it and makes the test fail if that clause is removed. [test-coverage-20261105T160419-jay-flowers]

After reordering fail-closed validation, use a branch-specific assertion, such as a distinct error-message substring, to verify which check rejected the input. [test-coverage-20261111T194158-jay-flowers] When `resolvePluginConfigDirs` moved the HOME check ahead of the XDG check, `TestGateAutoAnswer_RelativeXDGRefused` stayed green because its fixture had no HOME and now failed before reaching the relative-XDG check. [test-coverage-20261111T194158-jay-flowers] Test unset, empty, and relative values for each variable with the other variable set and unset; fixtures that always supply two valid absolute paths do not restore that coverage. [test-coverage-20261111T194158-jay-flowers]

Match error injection to the sequence of outcomes the branch needs: closing a SQLite store makes every query fail, so it cannot produce a clean miss followed by an error on a later lookup. [test-coverage-20261107T165130-jay-flowers, test-coverage-20261107T190427-jay-flowers] In dewey PR #163, `findStorePage` used a concrete `*store.Store` with no fault-injection seam, so a closed-store test could cover only the first error guard; because the prefix-loop guard was identical, the review resolution was to document the limitation in a test comment rather than add an interface solely for branch coverage. [test-coverage-20261107T165130-jay-flowers, test-coverage-20261107T190427-jay-flowers]

## Verify warnings at the response boundary

A unit test that checks a helper’s warning does not verify that the caller includes the warning in the public response. [test-coverage-20261105T162548-jay-flowers] Force the partial failure through the public tool entry point and assert both the presence and the content of the warning field. [test-coverage-20261105T162548-jay-flowers]

In dewey PR #156, `TestLinkSuperseded_Warnings` checked the warnings returned by `linkSuperseded`, but deleting the `StoreLearning` branch that populated `supersedes_warning` or renaming the response key still left the full suite green. [test-coverage-20261105T162548-jay-flowers] To exercise that response path, write content without YAML frontmatter to the target learning’s Markdown backup so the file leg of the supersession back-link fails while the store leg succeeds. [test-coverage-20261105T162548-jay-flowers]

For additive JSON fields that rely on `omitempty`, also assert that the keys are absent when the underlying data is missing; positive fixtures alone cannot catch a regression to always-present or default-valued fields. [test-coverage-20261110T175846-jay-flowers] In dewey PR #160, `newValidityStore` created only pages with validity data, so those fixtures could not verify omission. [test-coverage-20261110T175846-jay-flowers]

## Make limits, filters, and precedence affect the outcome

For multi-pass search, test a case where the first pass returns fewer than the limit and fallback matches outnumber the remaining slots; assert that the combined result respects the limit. [test-coverage-20261107T163415-jay-flowers] In dewey PR #157, `Search("foo-bar", 1)` exited before fallback and `Search("foo-bar", 20)` left spare slots, so neither test would catch dropping or miscalculating the remaining-slot cap. [test-coverage-20261107T163415-jay-flowers]

For query expansion, use a compound term alongside a plain term and assert both inclusion of a block containing the plain term and the expanded components and exclusion of a block containing only the components. [test-coverage-20261107T164713-jay-flowers] When a filter feeds downstream behavior, test all, none, and some qualifying: dewey’s `splitCompound` drops the one-character part of `x-kb`, leaving a query that matches any block containing `kb`, unlike the whole-term fallback when neither part of `a-b` qualifies. [test-coverage-20261107T165951-jay-flowers]

For an ordered resolver, add a fixture for each adjacent precedence pair in which both keys resolve, then assert which one wins. [test-coverage-20261107T164541-jay-flowers] In dewey PR #163, a plain-named page alongside `compiled/<same-name>` makes the exact-before-prefix rule in `findStorePage` observable; separate fixtures in which only one key hits cannot detect a reordering. [test-coverage-20261107T164541-jay-flowers]

When one config source is authoritative and others are only checked, test the authoritative source absent with a secondary source present; neither both-present nor both-absent tests can expose fallback to the wrong source. [test-coverage-20261111T152121-jay-flowers] In `gate-config-path-parity`, an absent home config and a valid XDG config must yield the default effective agents, not the XDG list. [test-coverage-20261111T152121-jay-flowers]

## Cover shared callers and production wiring

When behavior moves into a shared helper, find all callers, document the broadened capability surface, and pin at least one incidental consumer, especially one with a compatibility or neighborhood guarantee. [test-coverage-20261107T164018-jay-flowers] In dewey PR #163, moving bare-name fallback into `VaultStore.GetStorePage` extended it beyond the two named tools to forward `get_links`, traversal, `find_connections`, whiteboard, search snippets, journal, and `bulk_update_properties` reads, but no consumer fixture pinned that inherited behavior. [test-coverage-20261107T164018-jay-flowers]

For a shared result converter, enumerate every caller and either assert the new fields’ presence and values at each affected tool or explicitly gate that tool out of the change. [test-coverage-20261110T175845-jay-flowers] In dewey PR #160, `toSemanticResults` propagated validity and `as_of` enrichment to `similar` as well as `semantic_search` and `semantic_search_filtered`, but the test plan named only the latter two. [test-coverage-20261110T175845-jay-flowers]

When a handler receives an optional dependency through a setter, test the production registration path as well as the handler; a handler test that injects the dependency itself cannot detect a missing wiring call. [test-coverage-20261119T044805-jay-flowers] For `tools.Search.WithStore`, follow the `TestRegisterHealthTool_WithStore` precedent: construct `newServer(vc, false, WithPersistentStore(s))`, invoke the registered search tool with a scope, and assert that it does not return the no-store error. [test-coverage-20261119T044805-jay-flowers]

## Cover documented input paths and execution modes

Test changed behavior and result fields on every documented input path, including deprecated paths that still ship. [test-coverage-20261130T140208-jay-flowers] In dewey PR #313, `group_learners` added theme filtering and `deferred` to both result paths, but only `run_id` exercised deferral; extend the `in_scope` fixture, such as `TestDistillGroupLearners_RecordsGroupingConfig`, with a `min_theme_size` that actually defers a theme. [test-coverage-20261130T140208-jay-flowers]

Cross result outcomes with execution modes rather than assuming that a real-run assertion or a dry-run no-op covers the dry-run preview. [test-coverage-20261130T151149-jay-flowers] In the same PR #313, `rolling_pr` tests asserted `deferred_themes` for a real partial-deferral run and for all-deferred no-ops in both modes, but did not assert the nonzero count on the partial-deferral `dry_run` path that the distiller agent uses for `--dry-run`. [test-coverage-20261130T151149-jay-flowers]

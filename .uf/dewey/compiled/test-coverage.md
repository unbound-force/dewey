---
topic: test-coverage
tier: draft
compiled_at: 2026-12-14T08:28:20Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-coverage-20261101T183016-jay-flowers
  - test-coverage-20261102T031600-jay-flowers
  - test-coverage-20261105T160419-jay-flowers
  - test-coverage-20261105T162548-jay-flowers
---

# test-coverage

## Trace each required behavior to a test

When a MUST clause enumerates several behaviors, map each item to a concrete test before approving coverage; tests for sibling items can make the requirement look fully covered, and review feedback that names only some items can inadvertently narrow coverage. [test-coverage-20261101T183016-jay-flowers] During delta-spec review, turn comma-separated and parenthetical lists in MUST clauses into checklists and compare each item with the tests. [test-coverage-20261101T183016-jay-flowers]

In dewey’s `mcp-internal-store-access` change, comparing the Unified Page Enumeration requirement with the test names revealed that `hasProperty` filtering over the merged set was untested, even though namespace and tag filtering had dedicated integration helpers in `server_test.go`. [test-coverage-20261101T183016-jay-flowers]

## Make refactors observable in existing tests

When a refactor replaces or generalizes a function, an existing test can keep passing against the new implementation even though its name, comments, and assertions still describe the old behavior. [test-coverage-20261102T031600-jay-flowers] Search the test files for references to the replaced behavior and its error strings, then update the names, comments, and assertions in the same change so the tests distinguish the new behavior from the old. [test-coverage-20261102T031600-jay-flowers]

In dewey PR #138, `TestFindBlocksByTag_StoreListError` still described the learning-only fallback after `storeLearningTagResults` became `storePagesTagResults`, and its `err != nil` assertion passed because both implementations failed on a closed store. [test-coverage-20261102T031600-jay-flowers] Rename the test to reflect the generalized scope and assert that the error includes the new wrapper text, “list store pages for tag search.” [test-coverage-20261102T031600-jay-flowers]

## Exercise each clause of a short-circuit guard

In a Go guard such as `if page == nil || page.SourceID != want`, an empty-store fixture triggers the nil check and never evaluates the source-ID check, regardless of what the test case is named. [test-coverage-20261105T160419-jay-flowers] In dewey PR #156, covering the second clause in `resolveSupersededTarget` required a non-nil page with a mismatched source ID. [test-coverage-20261105T160419-jay-flowers]

Review compound guards by mentally deleting one clause at a time and asking which test would fail. [test-coverage-20261105T160419-jay-flowers] Give each clause a fixture that lets evaluation reach it and makes the test fail if that clause is removed. [test-coverage-20261105T160419-jay-flowers]

## Verify warnings at the response boundary

A unit test that checks a helper’s warning does not verify that the caller includes the warning in the public response. [test-coverage-20261105T162548-jay-flowers] Force the partial failure through the public tool entry point and assert both the presence and the content of the warning field. [test-coverage-20261105T162548-jay-flowers]

In dewey PR #156, `TestLinkSuperseded_Warnings` checked the warnings returned by `linkSuperseded`, but deleting the `StoreLearning` branch that populated `supersedes_warning` or renaming the response key still left the full suite green. [test-coverage-20261105T162548-jay-flowers] To exercise that response path, write content without YAML frontmatter to the target learning’s Markdown backup so the file leg of the supersession back-link fails while the store leg succeeds. [test-coverage-20261105T162548-jay-flowers]

---
topic: vault-search-index
tier: draft
compiled_at: 2026-12-28T08:58:17Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - vault-search-index-20261107T183538-jay-flowers
  - vault-search-index-20261107T202334-jay-flowers
  - vault-search-index-20261107T202335-jay-flowers
---

# vault-search-index

## Result ordering and test fixtures

Within a search pass, `SearchIndex` returns matches in posting-list order; the search path does not call `SortByRelevance`. [vault-search-index-20261107T183538-jay-flowers] Posting lists are `[]blockRef` slices appended in block-indexing order, and ties for the rarest term go to the first tied term in query order. [vault-search-index-20261107T202334-jay-flowers]

Because `BuildFrom` iterates a map, cross-page posting order can vary between runs. [vault-search-index-20261107T183538-jay-flowers, vault-search-index-20261107T202334-jay-flowers] Tests that assert same-pass result order should use a single-page fixture with an ordered block slice, as `compoundIndex(blocks...)` does in `vault/search_index_test.go`. [vault-search-index-20261107T183538-jay-flowers, vault-search-index-20261107T202334-jay-flowers]

## Store merging after a fallback pass

When a lower-precision fallback pass follows an exact pass, base the decision to merge store results on the exact-pass match count, not the total hit count. [vault-search-index-20261107T202335-jay-flowers] Otherwise, fallback hits can fill the result limit and silently displace store-only pages that contain the full ID. [vault-search-index-20261107T202335-jay-flowers]

To expose this regression, construct a test with zero exact matches and enough fallback-only hits to fill the result limit; without that limit pressure, the test will miss the displacement bug. [vault-search-index-20261107T202335-jay-flowers]

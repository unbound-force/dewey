---
topic: full-text-search
tier: draft
compiled_at: 2026-12-27T23:32:21Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - full-text-search-20261107T180210-jay-flowers
  - full-text-search-20261107T180214-jay-flowers
  - full-text-search-20261107T194151-jay-flowers
  - full-text-search-20261107T194156-jay-flowers
---

# full-text-search

## Preserve precision when merging search results

In two-pass full-text search, lower-precision results such as compound-term component matches or fuzzy matches can fill the result limit even when the exact pass leaves room for better matches from another source. [full-text-search-20261107T180210-jay-flowers, full-text-search-20261107T194151-jay-flowers] Return the exact-match count alongside the results so downstream consumers can use it both to decide whether to merge auxiliary results and to identify the high-precision prefix. [full-text-search-20261107T180210-jay-flowers, full-text-search-20261107T194151-jay-flowers] Keep that prefix first, insert higher-precision auxiliary matches next, and use fallback matches only for the remaining slots. [full-text-search-20261107T194151-jay-flowers, full-text-search-20261107T194156-jay-flowers]

In Dewey's compound-term search fix (PR #157, design D4), `SearchIndex.Search` returns the pass-one exact-match count, which `FullTextSearch` uses to gate the SQLite store merge and insert store-only exact-substring hits ahead of component fills. [full-text-search-20261107T180210-jay-flowers, full-text-search-20261107T194151-jay-flowers, full-text-search-20261107T194156-jay-flowers] The regression test `TestFullTextSearch_ComponentFillsDoNotDisplaceStoreExactID` verifies that component fills cannot crowd out a store-only page containing the full compound ID. [full-text-search-20261107T194151-jay-flowers, full-text-search-20261107T194156-jay-flowers]

## Preserve single-pass behavior when expansion is inactive

When expansion is inactive, return an exact-match count equal to the total number of hits, audit every downstream consumer with expansion both active and inactive, and test that the inactive path matches the old single-pass behavior. [full-text-search-20261107T180214-jay-flowers] Dewey kept results for queries without compound terms byte-for-byte identical to the pre-change single-pass results, preserving all 37 inherited tool semantics. [full-text-search-20261107T180214-jay-flowers]

---
topic: search-index
tier: draft
compiled_at: 2026-12-27T23:37:43Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - search-index-20261107T155643-jay-flowers
  - search-index-20261107T155644-jay-flowers
  - search-index-20261107T155646-jay-flowers
  - search-index-20261107T155649-jay-flowers
  - search-index-20261107T155650-jay-flowers
  - search-index-20261107T164125-jay-flowers
  - search-index-20261107T164715-jay-flowers
  - search-index-20261107T165250-jay-flowers
  - search-index-20261107T180212-jay-flowers
  - search-index-20261107T180215-jay-flowers
  - search-index-20261107T183536-jay-flowers
  - search-index-20261107T185451-jay-flowers
---

# search-index

## Compound terms and analyzer symmetry

Dewey’s in-memory search index in `vault/search_index.go` indexes hyphenated and underscored terms both whole and as eligible components, so plain queries such as `review` or `01` can now find blocks where the only occurrence is inside an ID such as `KB-REVIEW-ADJUD-01` [search-index-20261107T155643-jay-flowers].

Use `splitCompound` as the single source of truth for splitting on hyphens and underscores: `withCompoundComponents` uses it at indexing time, and `expandCompoundTerms` uses it at query time [search-index-20261107T155646-jay-flowers, search-index-20261107T180212-jay-flowers]. Change the component rule in the shared splitter rather than duplicating it on either side, so the index and query analyzer cannot silently drift apart [search-index-20261107T155646-jay-flowers, search-index-20261107T180212-jay-flowers].

The minimum term and component size is **two bytes**, not two characters: `tokenize` and `splitCompound` both use Go’s string `len()` [search-index-20261107T185451-jay-flowers]. A single multibyte rune can therefore qualify; for example, `x-中` expands to `中` even though the component is only one rune [search-index-20261107T185451-jay-flowers]. Document the threshold in bytes to preserve inherited tokenization behavior, and treat a switch to rune counting as a separately specified behavior change [search-index-20261107T185451-jay-flowers].

## Exact-first search and result merging

Run the existing exact-term AND query unchanged as the first pass, and run the expanded pass only if the query contains an expandable compound and the exact hits leave room under the limit [search-index-20261107T155644-jay-flowers, search-index-20261107T155650-jay-flowers]. Deduplicate the second pass against first-pass UUIDs with a skip set checked inside the shared match loop, and cap it at the remaining capacity [search-index-20261107T155644-jay-flowers, search-index-20261107T155650-jay-flowers]. Queries with no expandable compound or enough exact hits retain the original single-pass path [search-index-20261107T155650-jay-flowers].

Evaluate exact-first behavior on the merged output, not just within the index [search-index-20261107T155649-jay-flowers]. `SearchIndex.Search` has one production caller, `vault.Client.FullTextSearch`, and gating its store merge on the total in-memory hit count let component fills consume the limit and hide store-only pages, reproducing the symptom of issue #90 for affected queries [search-index-20261107T164125-jay-flowers]. For truncated-ID queries in particular, component hits could displace store-only exact-substring LIKE hits [search-index-20261107T155649-jay-flowers].

Return the first-pass exact-match count separately and use it, rather than the total hit count, to decide whether to merge store results [search-index-20261107T183536-jay-flowers]. The merged priority is vault exact hits, then store-only hits, then component fills [search-index-20261107T180215-jay-flowers]. When a change increases a supplier’s hit count, audit downstream consumers that gate on the result limit even if their own code is nominally out of scope [search-index-20261107T164125-jay-flowers].

## Regression tests

Test a query that mixes a compound term with a plain word, and assert that a block matching only the compound’s components is excluded [search-index-20261107T164715-jay-flowers]. Compound-only and plain-only tests cannot catch a rewrite that drops the unchanged plain term and breaks whole-query AND semantics [search-index-20261107T164715-jay-flowers].

Assert the returned exact-match count directly for both zero and positive counts, and add an integration test with a positive exact count that verifies the ordering of all three result classes: vault exact hits, store-only hits, and component fills [search-index-20261107T180215-jay-flowers].

## Indexing hot path and slice ownership

`indexBlocksLocked` visits every block recursively on each `BuildFrom` and `ReindexPage`, so an extra allocation per block adds up across a vault [search-index-20261107T165250-jay-flowers]. Preserve lazy copying in `withCompoundComponents`: it returns the input slice unchanged if no compound is found and copies only when it encounters the first compound [search-index-20261107T165250-jay-flowers]. The returned slice may therefore alias the input; the current caller is safe because it passes the fresh slice from `tokenize(b.Content)`, so subsequent link and tag appends cannot affect another holder of the backing array [search-index-20261107T165250-jay-flowers]. The `openspec/changes/index-pipeline-performance` work covers embedding batching, source fetching, and index concurrency, not allocations in `search_index.go` [search-index-20261107T165250-jay-flowers].

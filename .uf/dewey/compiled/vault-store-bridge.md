---
topic: vault-store-bridge
tier: draft
compiled_at: 2026-12-28T08:58:44Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - vault-store-bridge-20261101T183011-jay-flowers
  - vault-store-bridge-20261102T031549-jay-flowers
  - vault-store-bridge-20261102T031550-jay-flowers
  - vault-store-bridge-20261102T031557-jay-flowers
  - vault-store-bridge-20261102T031559-jay-flowers
  - vault-store-bridge-20261107T190412-jay-flowers
  - vault-store-bridge-20261107T190413-jay-flowers
  - vault-store-bridge-20261107T190420-jay-flowers
---

# vault-store-bridge

## Read-through freshness and cache precedence

The live store fallback handles in-memory misses only: pages hydrated at startup by `LoadExternalPages` remain authoritative in memory [vault-store-bridge-20261101T183011-jay-flowers]. `GetPage`, `GetPageBlocksTree`, and `GetBlock` return cached entities directly, while `GetAllPages`, `FullTextSearch`, and `FindBlocksByTag` use `seen` deduplication to skip store results for names already known in memory [vault-store-bridge-20261101T183011-jay-flowers].

`store_compiled` replaces a page by deleting and reinserting it under the same name, but it holds only `*store.Store` and cannot invalidate the hydrated entry [vault-store-bridge-20261101T183011-jay-flowers]. Re-storing a page that was hydrated at startup therefore serves the stale copy until `reload` [vault-store-bridge-20261101T183011-jay-flowers]. Either wire replacement writers into the cache owner's invalidation path or limit the documented freshness guarantee to pages first added during the current session; do not claim staleness is impossible while hydrated entries retain precedence [vault-store-bridge-20261101T183011-jay-flowers].

## Bridge boundaries and lookup parity

The `VaultStore` helpers `GetStorePage`, `ListStorePages`, and `SearchStoreBlocks` centralize nil-store checks and error wrapping [vault-store-bridge-20261102T031549-jay-flowers]. When `storeLearningTagResults` was generalized into `storePagesTagResults`, it retained direct `.store.` access because the tag matcher needed the row's `SourceID`, which the bridge's converted entity omits [vault-store-bridge-20261102T031549-jay-flowers]. Review changed lines for direct `.store.` dereferences, then either extend the bridge to return the entity alongside its source ID or document why the caller bypasses it [vault-store-bridge-20261102T031549-jay-flowers].

In PR #138, the in-memory index uses Unicode-aware `strings.ToLower`, but the SQLite fallback uses `WHERE name = ? COLLATE NOCASE`, which folds only ASCII [vault-store-bridge-20261102T031550-jay-flowers]. SQL-side folding addressed the uppercase `T` in learning-page ISO timestamps, where lowercasing the input would break exact-name lookup [vault-store-bridge-20261102T031550-jay-flowers]. A wrong-case lookup for a store-only page with non-ASCII cased characters can therefore miss in the live fallback but succeed after a restart, when hydration rekeys the page with `ToLower` [vault-store-bridge-20261102T031550-jay-flowers]. Check that both tiers fold the same alphabet; if they do not, document the divergence in GoDoc and scope the spec accordingly, or perform the folding in Go [vault-store-bridge-20261102T031550-jay-flowers].

In PR #163, a bare-name miss in `GetStorePage` tries `compiled/<name>` first, then `learning/<name>` [vault-store-bridge-20261107T190412-jay-flowers]. Put shorthand resolution in `findStorePage`, the store fallback behind the shared `GetStorePage` conversion in `vault/vault_store.go`, rather than in individual tools [vault-store-bridge-20261107T190413-jay-flowers]. This lets `get_page`, forward `get_links` lookups, `traverse` start-page lookups, `get_whiteboard`, and the read stage of `bulk_update_properties` inherit shorthand resolution, while UUID lookups such as `get_block` stay exact because they bypass it [vault-store-bridge-20261107T190413-jay-flowers].

## Write-guard scope and failure tests

The read bridge and its membership-based write guard should use the same source predicate unless the asymmetry and its recovery path are documented [vault-store-bridge-20261102T031557-jay-flowers]. In PR #138, read merges use `ListPagesExcludingSource("disk-local")` because vault files are the source of truth for local content, but the guard follows `checkStoreBackedWrite` → `StorePageMeta` → `GetPageFoldCase` and matches rows from any source [vault-store-bridge-20261102T031557-jay-flowers]. If a vault file is deleted externally between indexing runs, the stale `disk-local` row can block writes even though the page is absent from memory and the store bridge does not serve it [vault-store-bridge-20261102T031557-jay-flowers]. In that state, `create_page` reports “page already exists,” while append, delete, and rename report “read-only (source: disk-local)”; the former create-if-missing behavior remains unavailable until a reindex purges the row [vault-store-bridge-20261102T031557-jay-flowers].

Bare-name shorthand in PR #163 (issue #140) illustrates the safer direction of asymmetry: reads gain aliases, but the `StorePageMeta` write guard bypasses shorthand and keeps exact name resolution, so `create_page("gateway")` can still succeed alongside `compiled/gateway` [vault-store-bridge-20261107T190413-jay-flowers, vault-store-bridge-20261107T190420-jay-flowers]. When broadening read-through name resolution, audit the write flows rather than just the read callers: enumerate `CreatePage`, `AppendBlockInPage`, `UpdateBlock`, `RemoveBlock`, `DeletePage`, and `RenamePage`, and verify that each resolves its target through a mechanism the new shorthand cannot affect [vault-store-bridge-20261107T190412-jay-flowers].

Test lookup failure separately from ordinary guard rejection: treating a store error as “not found” lets a create-if-missing write fall through precisely when the backing store is failing [vault-store-bridge-20261102T031559-jay-flowers]. In PR #138, every new read-through fallback had a close-the-store error test, but propagation of `StorePageMeta` errors across five write methods went untested [vault-store-bridge-20261102T031559-jay-flowers]. Include the guard alongside the read paths in the fault-injection plan and verify that lookup errors propagate rather than allowing writes [vault-store-bridge-20261102T031559-jay-flowers].

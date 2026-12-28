---
topic: vault-store
tier: draft
compiled_at: 2026-12-28T08:58:28Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - vault-store-20261107T155954-jay-flowers
  - vault-store-20261107T160003-jay-flowers
  - vault-store-20261107T164000-jay-flowers
  - vault-store-20261107T165133-jay-flowers
---

# vault-store

## Keep read shorthand out of mutations

Keep convenience name resolution on the read path, and add a regression test that proves mutations cannot use it [vault-store-20261107T155954-jay-flowers]. In dewey PR #163, `findStorePage` checks the exact name first, then tries `compiled/<name>` and `learning/<name>` for a bare name, stopping at the first match [vault-store-20261107T155954-jay-flowers, vault-store-20261107T165133-jay-flowers]. The write guard `StorePageMeta` keeps its own exact `GetPageFoldCase` lookup, and `resolvePromotePage` still rejects ambiguous names because promotion changes a trust tier [vault-store-20261107T155954-jay-flowers].

## Audit callers before widening a shared fallback

The intended tool scope in PR #163 was `get_page` and `get_page_blocks_tree`, but both `vault.Client` read methods (`GetPage` and `GetPageBlocksTree`) use the shared `VaultStore.GetStorePage` fallback, so shorthand implemented there reaches callers beyond those tools [vault-store-20261107T155954-jay-flowers, vault-store-20261107T160003-jay-flowers, vault-store-20261107T164000-jay-flowers]. Forward `get_links` passes raw tool input to `client.GetPageBlocksTree`, so it inherits the shorthand [vault-store-20261107T160003-jay-flowers]. The breadth-first search start in `traverse`, whiteboard reads, and reads in `bulk_update_properties` also inherit it; of these extra consumers, only `bulk_update_properties` was caught in design review [vault-store-20261107T164000-jay-flowers].

Before broadening a shared fallback, search for every caller of `GetPage` and `GetPageBlocksTree`, then pin each raw-input consumer’s behavior with a test or scope the shorthand to the intended call sites [vault-store-20261107T164000-jay-flowers].

## Document the limits of store-close tests

Tests such as `TestGetPage_StoreErrorSurfaces` and `TestGetPageBlocksTree_StoreErrorSurfaces` inject failures by closing the SQLite store, which fails the first query [vault-store-20261107T165133-jay-flowers]. They cannot exercise the branch in `findStorePage` where an earlier lookup completes without a match and a later prefix lookup fails, because `vs.store` is a concrete `*store.Store` with no fault-injection seam [vault-store-20261107T165133-jay-flowers].

When that branch repeats an already-tested guard line for line—the same `GetPageFoldCase` call, the same `sp != nil || err != nil` condition, and the same return—document the coverage gap in a test comment [vault-store-20261107T165133-jay-flowers]. Under the Zero-Waste Mandate, do not convert the shared store field to an interface solely to cover that branch: the change would affect every `VaultStore` method that uses the field [vault-store-20261107T165133-jay-flowers].

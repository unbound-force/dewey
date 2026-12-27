---
topic: dewey
tier: draft
compiled_at: 2026-12-27T23:28:27Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - dewey-20261109T000417-jay-flowers
  - dewey-20261111T214609-jay-flowers
  - dewey-20261112T190028-jay-flowers
---

# dewey

## Dual-write fixes

Dewey’s dual-write fixes write to the properties store before updating the Markdown backup; this ordering applies to `fixAnchorDrift` and `markStaleUnverified` in `tools/lint_anchors.go` [dewey-20261109T000417-jay-flowers]. If the backup write fails after the store write succeeds, the persisted state changes even though the fix counter reports the item as unfixed [dewey-20261109T000417-jay-flowers]. New fix paths that count successes should either surface a partial-write warning, as `store_learning` does with `supersedes_warning` for its supersedes back-link, or verify that both writes can succeed before counting the fix [dewey-20261109T000417-jay-flowers].

## Read-only anchor verification

The read-only `verify_candidates` feature reuses `lint_anchors`’ `anchorChecker` and distinguishes three pass outcomes: `checked`, `skipped`, and `failed` [dewey-20261111T214609-jay-flowers]. A pass is `checked` only if it runs to completion [dewey-20261111T214609-jay-flowers]. A pass is `skipped` when it does not apply, such as when the vault is not a Git repository; this is not an error, and the downstream human gate still runs [dewey-20261111T214609-jay-flowers]. A pass interrupted by a Git error, cancellation, or budget exhaustion is `failed` and must return an MCP `IsError`, with any results collected before the failure included only as explicitly unverified context [dewey-20261111T214609-jay-flowers].

## MCP tool counts

The documented count of 51 MCP tools after explicit supersession in compile is the union across server configurations, not the count for any single configuration: DataScript read-write has the richest tool set at 50, and `reload` is vault-only [dewey-20261112T190028-jay-flowers]. PR #150 replaced the min/max ranges in `TestNewServer_ToolCount` in `server_test.go` with exact per-configuration counts and per-category comments; the old ranges could silently tolerate drift between registered tools and documented counts [dewey-20261112T190028-jay-flowers].

When adding an MCP tool, update the exact counts in `TestNewServer_ToolCount` and the union count in `README.md` and `AGENTS.md` together, then regenerate `.uf/dewey/manifest.md` with `dewey manifest` [dewey-20261112T190028-jay-flowers]. The byte-identity tests for the embeds in `agents.go` and `slash_commands.go` do not catch a stale count in the prose [dewey-20261112T190028-jay-flowers].

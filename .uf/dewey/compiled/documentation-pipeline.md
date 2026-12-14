---
topic: documentation-pipeline
tier: draft
compiled_at: 2026-12-14T08:27:54Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-pipeline-20261105T141107-jay-flowers
  - documentation-pipeline-20261105T141108-jay-flowers
  - documentation-pipeline-20261105T180338-jay-flowers
  - documentation-pipeline-20261105T180340-jay-flowers
---

# documentation-pipeline

## Scope documentation by contract changes

Dewey OpenSpec proposals that call for updating `AGENTS.md` only “if structure changes” miss changes to tool contracts, because the file’s per-tool API sections document inputs, return values, and automatic fields [documentation-pipeline-20261105T141107-jay-flowers, documentation-pipeline-20261105T180340-jay-flowers].

PR #156 added the `evidence`, `validity`, and `supersedes` inputs and the automatic `as_of` field to `store_learning`; it updated the README and MCP tool description but left the Store Learning API section in `AGENTS.md` documenting the old contract [documentation-pipeline-20261105T180340-jay-flowers].

## Make required documentation work explicit

For an MCP tool contract change, the documentation phase must explicitly task both the API section and Recent Changes bullet in `AGENTS.md`, as well as a sync issue in `unbound-force/website` with `--label docs`; README and tool-description updates alone do not satisfy those requirements [documentation-pipeline-20261105T141108-jay-flowers].

PR #156 repeated this omission: phase 6 of `tasks.md` covered `server.go` and the README but did not task those required documentation surfaces [documentation-pipeline-20261105T141108-jay-flowers].

## Verify sync issues against shipped behavior

Review docs-sync issue bodies against the shipped contract, checking allowed values, defaults, and failure behavior rather than just the tool list [documentation-pipeline-20261105T180338-jay-flowers].

For PR #156, website#380 listed `validity` as `current`, `superseded`, or `historical` and claimed a default of `current`; the shipped enum also includes `stale-unverified`, and an absent value means unknown rather than defaulting to `current` [documentation-pipeline-20261105T180338-jay-flowers].

The same issue claimed that `as_of` had a wall-clock fallback, but the shipped implementation omits `as_of` on failure [documentation-pipeline-20261105T180338-jay-flowers].

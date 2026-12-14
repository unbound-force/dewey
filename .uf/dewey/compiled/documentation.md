---
topic: documentation
tier: draft
compiled_at: 2026-12-14T08:27:39Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-20261101T142554-jay-flowers
  - documentation-20261101T183008-jay-flowers
  - documentation-20261102T031552-jay-flowers
---

# documentation

## Review documentation gates against requirements and policy

The docs-gate tasks are the plan of record for a spec’s documentation gates, but they are often scoped from the proposal’s “What Changes” headlines rather than the delta spec’s full requirement list or the project’s documentation-gate checklist. [documentation-20261101T142554-jay-flowers]

That shortcut can miss entire documentation surfaces, such as prior-spec artifacts under `specs/` when a change extends earlier behavior, even if the gate checklist explicitly names that surface. [documentation-20261101T142554-jay-flowers] It can also miss requirements that lack their own headline, such as a CLI error-output change or a change to a secondary tool like `get_block` or `reload`. [documentation-20261101T142554-jay-flowers]

Before approving the documentation plan, compare the docs-gate task list against **both** the delta spec’s full requirement list and the project’s documentation-gate checklist. [documentation-20261101T142554-jay-flowers]

## Verify affected-tool lists against the diff

When a documentation update lists affected tools, check the list against the actual changed surface in the diff—such as the changed backend methods, the spec task list, or the `AGENTS.md` entry—rather than against the document’s existing tool tables. [documentation-20261101T183008-jay-flowers]

In `mcp-internal-store-access`, the README’s new read-tools paragraph omitted `get_page_blocks_tree` because the README did not document that tool individually, while `AGENTS.md` and the website sync issue listed all six affected tools from the code. [documentation-20261101T183008-jay-flowers] Reviewing the list against the diff catches omissions that reviewing it against existing documentation silently preserves. [documentation-20261101T183008-jay-flowers]

## Round-trip displayed names through lookup

For a unified read surface, document the name form each tool accepts, and review the documentation by following the same path a caller would: enumerate → copy the displayed name → check the documented lookup name. [documentation-20261102T031552-jay-flowers]

In Dewey, `list_pages` displays a compiled article’s bare `OriginalName` topic, but `get_page` requires the canonical `compiled/<topic>` form, so copying the displayed name directly into `get_page` returns not-found. [documentation-20261102T031552-jay-flowers] By contrast, `promote` resolves bare names against `compiled/` first and then `learning/`, as documented in the README tool table, the README CLI section, the MCP tool description, and the JSON schema. [documentation-20261102T031552-jay-flowers] The lookup mismatch is the same failure mode Dewey #91 recorded for `promote` before it gained shorthand resolution. [documentation-20261102T031552-jay-flowers]

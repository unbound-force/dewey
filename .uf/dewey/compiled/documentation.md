---
topic: documentation
tier: draft
compiled_at: 2026-12-27T23:30:09Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-20261101T142554-jay-flowers
  - documentation-20261101T183008-jay-flowers
  - documentation-20261102T031552-jay-flowers
  - documentation-20261102T212726-jay-flowers
  - documentation-20261103T203140-jay-flowers
  - documentation-20261107T162708-jay-flowers
  - documentation-20261107T162710-jay-flowers
  - documentation-20261107T162717-jay-flowers
  - documentation-20261107T162719-jay-flowers
  - documentation-20261107T193430-jay-flowers
  - documentation-20261107T193432-jay-flowers
  - documentation-20261107T201453-jay-flowers
  - documentation-20261107T201459-jay-flowers
  - documentation-20261110T153317-jay-flowers
  - documentation-20261110T190955-jay-flowers
  - documentation-20261110T231007-jay-flowers
  - documentation-20261110T231008-jay-flowers
  - documentation-20261110T235117-jay-flowers
  - documentation-20261111T151739-jay-flowers
  - documentation-20261112T123927-jay-flowers
---

# documentation

## Review documentation gates against requirements and policy

The docs-gate tasks are the plan of record for a spec’s documentation gates, but they are often scoped from the proposal’s “What Changes” headlines rather than the delta spec’s full requirement list or the project’s documentation-gate checklist. [documentation-20261101T142554-jay-flowers]

That shortcut can miss entire documentation surfaces, such as prior-spec artifacts under `specs/` when a change extends earlier behavior, even if the gate checklist explicitly names that surface. [documentation-20261101T142554-jay-flowers] It can also miss requirements that lack their own headline, such as a CLI error-output change or a change to a secondary tool like `get_block` or `reload`. [documentation-20261101T142554-jay-flowers]

Before approving the documentation plan, compare the docs-gate task list against **both** the delta spec’s full requirement list and the project’s documentation-gate checklist. [documentation-20261101T142554-jay-flowers]

Treat scaffold output as a documentation surface: when `dewey init` starts writing a new user-facing file, schedule updates to both the README command reference and the CLI table. [documentation-20261110T231007-jay-flowers] When a sibling or external repository must implement a contract, such as the grammar for a question marker, schedule publication in stable public documentation rather than relying on a `design.md` that moves under `openspec/changes/archive/`. [documentation-20261110T231008-jay-flowers]

When a docs diff changes quoted quality-gate values, compare the old and new values with CI before flagging tampering. [documentation-20261103T203140-jay-flowers] In Dewey PR #144, the Gaze example in `AGENTS.md` moved into alignment with `.github/workflows/ci.yml`, which was unchanged by the PR, so the edit fixed documentation drift rather than modifying the gate. [documentation-20261103T203140-jay-flowers] The Curator flags documentation drift; the Adversary flags gate tampering, such as a change to the CI gate itself or documentation diverging from CI to mask a failure. [documentation-20261103T203140-jay-flowers]

## Verify affected-tool lists against the diff

When a documentation update lists affected tools, check the list against the actual changed surface in the diff—such as the changed backend methods, the spec task list, or the `AGENTS.md` entry—rather than against the document’s existing tool tables. [documentation-20261101T183008-jay-flowers]

In `mcp-internal-store-access`, the README paragraph omitted `get_page_blocks_tree`, while `AGENTS.md` and the website sync issue included it. [documentation-20261101T183008-jay-flowers] That difference was not a missing MCP tool in the README: `GetPageBlocksTree` is an internal backend method, and the registered `get_page` tool returns the recursive block tree. [documentation-20261107T162710-jay-flowers, documentation-20261107T162719-jay-flowers] Reviewing the list against the diff catches omissions that reviewing it against existing documentation silently preserves. [documentation-20261101T183008-jay-flowers]

Use the diff to find the affected behavior, then use the `mcp.AddTool` registrations in `server.go` to verify every callable name in the README, `AGENTS.md`, website sync issues, and OpenSpec capability text or acceptance scenarios. [documentation-20261107T162708-jay-flowers, documentation-20261107T162710-jay-flowers, documentation-20261107T162717-jay-flowers, documentation-20261107T162719-jay-flowers] A name that appears in prose but not in the README tool tables deserves a closer look, but neither the tables nor the legacy contract at `specs/004-unified-content-serve/contracts/mcp-tools.md` establishes callability. [documentation-20261107T162708-jay-flowers, documentation-20261107T162717-jay-flowers]

## Round-trip displayed names through lookup

For a unified read surface, document the name form each tool accepts, and review the documentation by following the same path a caller would: enumerate → copy the displayed name → check the documented lookup name. [documentation-20261102T031552-jay-flowers]

Dewey’s `get_page` now resolves bare names, and name-based internal reads share that resolution. [documentation-20261107T162717-jay-flowers, documentation-20261107T162719-jay-flowers]

### Earlier lookup behavior

In Dewey, `list_pages` displays a compiled article’s bare `OriginalName` topic, but `get_page` requires the canonical `compiled/<topic>` form, so copying the displayed name directly into `get_page` returns not-found. [documentation-20261102T031552-jay-flowers] By contrast, `promote` resolves bare names against `compiled/` first and then `learning/`, as documented in the README tool table, the README CLI section, the MCP tool description, and the JSON schema. [documentation-20261102T031552-jay-flowers] The lookup mismatch is the same failure mode Dewey #91 recorded for `promote` before it gained shorthand resolution. [documentation-20261102T031552-jay-flowers]

## Describe shared behavior at the seam

When behavior is implemented at a shared code path, name that path as the scope of the change and introduce any consumer examples with “including,” rather than presenting a closed list. [documentation-20261107T193430-jay-flowers, documentation-20261107T193432-jay-flowers, documentation-20261107T201453-jay-flowers, documentation-20261107T201459-jay-flowers] Verify the scope against the actual call sites, not just the handlers touched by the diff, and mirror non-exhaustive spec wording in the README and proposal. [documentation-20261107T193430-jay-flowers, documentation-20261107T193432-jay-flowers, documentation-20261107T201459-jay-flowers]

In Dewey PR #163, the bare-name fallback lived in `VaultStore.GetStorePage` behind `GetPage` and `GetPageBlocksTree`, so the behavior was not limited to the four consumers initially listed in the docs. [documentation-20261107T193432-jay-flowers, documentation-20261107T201453-jay-flowers, documentation-20261107T201459-jay-flowers] For example, `journal_range` reads slash-free date names through `GetPage`, so `compiled/2026-11-07` can surface as a journal entry; decision tools and search context enrichment also use the shared path. [documentation-20261107T193430-jay-flowers, documentation-20261107T201459-jay-flowers]

## Keep tool descriptions and CLI help in sync

When an MCP tool gains a capability, update its user docs, handler GoDoc, and `mcp.AddTool` description together; Dewey’s documentation gate did not explicitly name registry descriptions, and the `lint` description fell behind as checks were added. [documentation-20261110T153317-jay-flowers] Review the `jsonschema` tags in `types/tools.go` and the registration descriptions in `server.go` independently: after PR #160, the schema descriptions reflected the new behavior, but `semantic_search` still advertised cosine-similarity ranking and `semantic_search_filtered` still omitted the validity filter in the registry. [documentation-20261110T190955-jay-flowers]

When retiring a behavioral claim, search for the old wording and its synonyms across the README, `AGENTS.md`, and CLI `Long` and `Short` help strings; schedule an update for each hit or record why it is out of scope. [documentation-20261111T151739-jay-flowers] In Dewey, “resolves contradictions temporally (newer wins)” appeared in both the README and the long help shown by `dewey compile --help`. [documentation-20261111T151739-jay-flowers] Apply the same check to additions: a new lint kind belongs in the enumerating `dewey lint` long help and the `AGENTS.md` lint CLI row, not only in the README. [documentation-20261111T151739-jay-flowers]

For a new Dewey CLI subcommand, schedule both `AGENTS.md` edits: add a row to the CLI Commands table and append the subcommand to the `cli.go` parenthetical in the Architecture section. [documentation-20261110T235117-jay-flowers]

## State retry and output guarantees precisely

Distinguish retries from total attempts: `for attempt := 0; attempt <= MaxRetries; attempt++` permits `MaxRetries + 1` requests, so a retry limit of five permits six requests. [documentation-20261102T212726-jay-flowers] Write “one initial attempt plus up to N retries,” and cross-check the README against the functional requirement and retry constant before merge. [documentation-20261102T212726-jay-flowers]

Use “same verdict and output shape” rather than “byte-identical” when CLI error text can legitimately change. [documentation-20261112T123927-jay-flowers] In Dewey #191, output was byte-for-byte identical for verdicts that reached file evaluation, but config-directory resolution refusals kept the same decision while rewording the Reason and Fix text. [documentation-20261112T123927-jay-flowers] Correct overbroad guarantees in the repository docs before copying them into website sync issues or comments. [documentation-20261112T123927-jay-flowers]

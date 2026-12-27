---
topic: dewey-distill
tier: draft
compiled_at: 2026-12-27T23:28:41Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - dewey-distill-20261111T145115-jay-flowers
  - dewey-distill-20261111T151735-jay-flowers
  - dewey-distill-20261111T224157-jay-flowers
---

# dewey-distill

## Scope the pipeline by review pages

The `/dewey-distill` scope gate approves two independent choices: which tags to compile and whether to curate a named knowledge store, all stores, or no stores. [dewey-distill-20261111T145115-jay-flowers] Curated `knowledge/` pages are store-scoped and have no tag prefix in their names, so they match a tag only through the `tag` property, which is often absent. [dewey-distill-20261111T145115-jay-flowers] A downstream selector that uses only the approved tags therefore silently misses curation candidates. [dewey-distill-20261111T145115-jay-flowers]

The review of `dewey-distill-verify-step` (issue #151) found that KD-FR-104’s “approved tags OR produced pages” alternatives diverge on curation: only the pages selector can cover all three namespaces in the promotable queue. [dewey-distill-20261111T145115-jay-flowers] Scope downstream steps by the pages the review gate will present, not by approved tags alone. [dewey-distill-20261111T145115-jay-flowers]

## Check result fields before wiring selectors

When command prose passes one tool’s output to another tool’s selector, read the producer’s result struct and name the exact field or construction rule the consumer needs. [dewey-distill-20261111T224157-jay-flowers] In PR #197, the verify-step instruction to pass page names exactly as the pipeline reported them failed for compile and curate. [dewey-distill-20261111T224157-jay-flowers] Compile reports a filesystem `path` such as `.uf/dewey/compiled/auth.md` and a `topic`, so construct the store page name as `compiled/{topic}` rather than passing the path to verify’s exact-match pages selector. [dewey-distill-20261111T224157-jay-flowers] Curate reports only per-store `FilesCreated` counts, not page names, so its result alone cannot supply the curation candidates to the selector. [dewey-distill-20261111T224157-jay-flowers]

## Update the command and curator access together

When adding an MCP tool, update the tracked command in `.opencode/commands/dewey-distill.md` and its byte-identical embedded copy in `slash_commands.go`. [dewey-distill-20261111T151735-jay-flowers] Update the curator allowlist in `.opencode/agents/curator.md` and its byte-identical embedded copy in `deweyAgentDefinitions` in `agents.go`, as well as the allowlist slice in `cli_test.go`. [dewey-distill-20261111T151735-jay-flowers]

`TestInitCmd_ScaffoldsDeweyDistillFromMap` checks both that `agentAllowlistEntries` matches the expected set and, independently, that no registered tool named in the command is missing from the allowlist. [dewey-distill-20261111T151735-jay-flowers] Agent tool access is constitution-protected, so record the allowlist extension as a deliberate decision rather than treating it as an incidental command edit. [dewey-distill-20261111T151735-jay-flowers]

---
topic: openspec
tier: draft
compiled_at: 2026-12-27T23:33:59Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - openspec-20261101T142550-jay-flowers
  - openspec-20261101T142555-jay-flowers
  - openspec-20261107T155432-jay-flowers
  - openspec-20261107T155645-jay-flowers
  - openspec-20261107T164822-jay-flowers
  - openspec-20261107T190231-jay-flowers
  - openspec-20261107T194153-jay-flowers
  - openspec-20261107T202321-jay-flowers
  - openspec-20261108T233323-jay-flowers
  - openspec-20261110T231006-jay-flowers
  - openspec-20261110T232730-jay-flowers
  - openspec-20261110T232732-jay-flowers
  - openspec-20261110T232734-jay-flowers
  - openspec-20261110T235114-jay-flowers
  - openspec-20261110T235119-jay-flowers
  - openspec-20261111T011029-jay-flowers
  - openspec-20261111T020758-jay-flowers
  - openspec-20261111T145932-jay-flowers
  - openspec-20261111T151730-jay-flowers
  - openspec-20261111T152118-jay-flowers
  - openspec-20261111T153246-jay-flowers
  - openspec-20261111T155456-jay-flowers
  - openspec-20261111T214608-jay-flowers
---

# openspec

## Find the governing contract before writing the proposal

Before registering a capability under **New Capabilities**, search both `openspec/specs/` and the older, larger Speckit tree at `specs/NNN-*/`; Dewey's `AGENTS.md` documents both workflows, and checking only OpenSpec can create two governing specs with no cross-reference. [openspec-20261101T142550-jay-flowers]
For example, `specs/004-unified-content-serve/` already governed `unified-content-serve`, including its MCP tool contracts, when the same name was proposed as a new OpenSpec capability. [openspec-20261101T142550-jay-flowers]

Before declaring **Modified Capabilities: None**, search `openspec/changes/*/specs/` too: an unarchived delta can be the only written contract for a capability. [openspec-20261111T145932-jay-flowers, openspec-20261110T232734-jay-flowers]
In Dewey, the pending knowledge-distillation requirements constrain compile's prompt payloads through Prompt-Mode Fallback Compatibility, so a prompt rewrite or distill review-gate extension must address that capability or explicitly supersede the conflicting clause. [openspec-20261111T145932-jay-flowers]
Also check Speckit for pinned behavior and text, such as the lint remediation text in `013 FR-008`, as part of the `AGENTS.md` documentation gate. [openspec-20261111T145932-jay-flowers]

For review, compare the proposal's Capabilities section with the actual delta files and the existing requirement text; look for both flat `specs/<capability>.md` and nested `specs/<capability>/spec.md` files before concluding a delta is missing. [openspec-20261110T232730-jay-flowers, openspec-20261110T232732-jay-flowers]
Flat files dominate Dewey's historical corpus, but both layouts have precedent, so a nested-only glob is not a reliable review check. [openspec-20261107T194153-jay-flowers, openspec-20261107T202321-jay-flowers, openspec-20261110T232732-jay-flowers]

## Write deltas that can become canonical specs

Delta text flows into `openspec/specs/<capability>/` at sync or archive, so resolve `[NEEDS CLARIFICATION]` markers through a human decision before the spec-review gate and rewrite the requirements and scenarios to stand on their own. [openspec-20261101T142555-jay-flowers]
A MUST with a scenario conditioned on an open clarification is not verifiable, and an agent-assumed default recorded in the design does not resolve the ambiguity in the spec. [openspec-20261101T142555-jay-flowers]

Use the repo-local template at `openspec/schemas/unbound-force/templates/spec.md`: include `## ADDED Requirements`, `## MODIFIED Requirements`, and `## REMOVED Requirements`, with an explicit empty marker such as Dewey's `_None._` rather than omitting a section. [openspec-20261107T155432-jay-flowers, openspec-20261107T194153-jay-flowers, openspec-20261108T233323-jay-flowers]
Use `### Requirement:` headings and RFC 2119 language; for a changed contract, put the new requirement under MODIFIED and preserve the old contract in a Previously paragraph. [openspec-20261107T194153-jay-flowers, openspec-20261108T233323-jay-flowers, openspec-20261110T232730-jay-flowers]
For example, changing the default ordering of `semantic_search` changes existing tool behavior and belongs under MODIFIED, not ADDED. [openspec-20261108T233323-jay-flowers]
Dewey's historical heading practice is mixed: `fix-embed-bare-string` used all three sections, while `dewey-distill` used only ADDED. [openspec-20261107T155645-jay-flowers]

Keep constitution checks in the change artifacts: Dewey's `openspec/config.yaml` requires `design.md` to reference the proposal's constitution alignment and `tasks.md` to include a constitution verification task. [openspec-20261107T164822-jay-flowers]

## Give shared contracts one owner

When two capabilities share a command or mechanism, designate one authoritative owner for each part of the contract and cross-reference it instead of restating it; otherwise later changes can update one copy and leave the other stale. [openspec-20261110T231006-jay-flowers, openspec-20261110T235114-jay-flowers]
In `curator-agent-human-gates`, the curator-agent delta owns the marker grammar and gate tool at `CA-FR-006` and `CA-FR-007`, and the knowledge-distillation delta references those requirements from `KD-FR-101` and `KD-FR-103`. [openspec-20261110T235114-jay-flowers]

When the deltas use FR IDs, record disjoint allocations in their headers, including ranges reserved for pending siblings: `KD-FR-001..099` was reserved for the still-unnumbered `dewey-distill` requirements so the changes would not collide regardless of archive order. [openspec-20261110T235114-jay-flowers]
After rebasing onto a landed sibling, move the draft to the next free range and record the landed allocations too; for example, allocate `CA-FR-013..014` after `CA-FR-001..008` and `CA-FR-009..012` rather than discovering a collision at archive time. [openspec-20261111T214608-jay-flowers]
Copy cross-reference paths from the delta that actually defines the ID: `LTV-FR-001` is in `openspec/changes/serialize-supersession-writes/specs/learning-temporal-validity/spec.md`, not in the unnumbered base delta at `openspec/changes/learning-temporal-validity/specs/learning-temporal-validity.md`. [openspec-20261111T151730-jay-flowers]

## Reconcile pending sibling changes before archive

If a MODIFIED delta targets a requirement in an unarchived sibling, archive the parent first so it creates the main spec; `openspec validate` reports the pending target only informationally, so record the hard archive-order dependency in the design risks. [openspec-20261111T152118-jay-flowers]
Keep the parent's requirement ID and title stable, and verify the Previously paragraph against the parent's actual delta text rather than relying on memory. [openspec-20261111T152118-jay-flowers]
`serialize-supersession-writes` and `gate-config-path-parity` are precedents for modifying pending requirements. [openspec-20261111T152118-jay-flowers]

If the changes instead use ADDED-only deltas, explicitly name the older requirement and carve out the part the new requirement supersedes; add tasks to update the same claim wherever else it appears, including the tracked command file and `AGENTS.md`. [openspec-20261110T235119-jay-flowers]
For example, the mandatory bash-invoked startup gate in `KD-FR-101` needed reconciliation with the pending `dewey-distill` restriction to MCP tools rather than CLI subcommands and the command file's MCP-only description. [openspec-20261110T235119-jay-flowers]
Superseding a design decision alone does not repair a factual assertion in a pending requirement: amend the sibling delta while it is still mutable or record how the new change supersedes it at archive. [openspec-20261111T153246-jay-flowers]

## Keep scope and verification records accurate

When review moves code or extracts a helper, update the proposal's Impact section, task file attributions, and documentation tasks to match the final diff. [openspec-20261111T011029-jay-flowers, openspec-20261111T020758-jay-flowers]
In `curator-agent-human-gates`, the gate ended up in `gate.go` and was registered in `main.go`, so the artifacts should not have directed readers to `cli.go` or told them to add `gate` to the wrong `AGENTS.md` parenthetical. [openspec-20261111T011029-jay-flowers]
In PR #187, extracting `splitFrontmatter` from `main.go`'s `parseLearningFrontmatter` also expanded the claimed production scope to an existing learning re-ingestion path, so the proposal and tasks needed to name the additional file. [openspec-20261111T020758-jay-flowers]

Diff copied `tasks.md` scaffolding against its source, including the header comment, phase checkpoints, and CI-parity task, and copy exact CI commands verbatim. [openspec-20261111T155456-jay-flowers]
In `gate-config-path-parity` (Dewey #191), the copied checkpoint dropped `-v` and `-coverprofile=coverage.out` and omitted `npx mega-linter-runner --flavor go` even though the header still promised MegaLinter at CI parity. [openspec-20261111T155456-jay-flowers]

## Open Conflicts

**Does every Modified Capabilities entry require a delta?** One reading treats the section as informational impact prose, citing `learning-temporal-validity` and `lint-anchor-drift` as precedents for listing affected capabilities while shipping only a new-capability delta. [openspec-20261110T232732-jay-flowers]
The stricter reading treats the section as a delta-set commitment under MP-012, especially because Dewey's pending deltas can serve as the effective capability registry. [openspec-20261110T232734-jay-flowers]
A contract-based review position distinguishes listed impact from a substantive change: if the implementation changes when an invariant holds or what a caller receives, the existing requirement needs a MODIFIED delta rather than being left stale, as with the supersession guarantee for a concurrent losing writer. [openspec-20261110T232730-jay-flowers, openspec-20261110T232734-jay-flowers]

**What numbering convention applies in Dewey?** The loaded meta-prompt pack's MP-002, MP-013, and MP-014 call for FR IDs, requirement-body ID lines, and an allocation header, while Dewey's local template and main capability specs use named `### Requirement:` headings without a numbering registry. [openspec-20261107T164822-jay-flowers, openspec-20261107T190231-jay-flowers, openspec-20261107T194153-jay-flowers]
Early corpus reports describe no requirement ID lines or allocation headers; another reports two deltas with FR IDs, `content-sanitizer` and `index-pipeline-performance`, but still no allocation headers. [openspec-20261107T155645-jay-flowers, openspec-20261107T164822-jay-flowers, openspec-20261107T190231-jay-flowers]
One review position rates a bare-named delta LOW as a corpus-consistent convention mismatch rather than a change-local defect; the repo-level options are to number the main specs and update `/opsx-propose`, or scope the pack rules through `meta-prompt-custom.md`. [openspec-20261107T190231-jay-flowers]

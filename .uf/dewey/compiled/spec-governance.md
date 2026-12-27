---
topic: spec-governance
tier: draft
compiled_at: 2026-12-27T23:39:25Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - spec-governance-20261102T221802-jay-flowers
  - spec-governance-20261105T141104-jay-flowers
  - spec-governance-20261107T162512-jay-flowers
  - spec-governance-20261107T171328-jay-flowers
  - spec-governance-20261111T151745-jay-flowers
  - spec-governance-20261111T205002-jay-flowers
---

# spec-governance

## Keep status metadata in sync

When a review fix changes a spec’s status, search the repository for the spec identifier and update every artifact that mirrors that status in the same change. [spec-governance-20261102T221802-jay-flowers] In Dewey, a change such as `Draft` or `In Progress` → `Complete` in `spec.md` also needs to reach the parenthetical status in the `AGENTS.md` Spec Organization list and any checklist that repeats it; search for an identifier such as `017-openai-compatible` to find stale copies. [spec-governance-20261102T221802-jay-flowers]

## Govern deferrals and supersessions

When a follow-up closes a deliberately deferred gap, make removal of the obsolete code comment an explicit task and link the closing change back to the originating issue and requirement. [spec-governance-20261107T171328-jay-flowers] Dewey spec 017’s FR-017 kept Vertex embedding doctor checks on the Ollama path and pointed to issue #143, filed by task T047. [spec-governance-20261107T171328-jay-flowers] The closing change, `doctor-vertex-embedding` (PR #158), made removal of the shared-path comment item 1.1 in `tasks.md`, recorded `originating_issue: 143` in `.openspec.yaml`, and cited FR-017 in the proposal’s Why section. [spec-governance-20261107T171328-jay-flowers]

When retiring a requirement from an archived spec, annotate the authoritative requirement and its acceptance criteria, not just the contracts that restate them. [spec-governance-20261111T151745-jay-flowers] In Dewey’s `explicit-supersession-in-compile` review, task 9.6 annotated `specs/013-knowledge-compile/contracts/{compile-tool,lint-tool}.md`, but FR-008 and its acceptance criterion in `specs/013-knowledge-compile/spec.md` still stated the retired newer-wins rule without a pointer to its replacement. [spec-governance-20261111T151745-jay-flowers] Inventory the descriptions that users and agents actually see, including MCP tool `Description` strings, CLI `Long` help, and tracked slash-command files along with their byte-mirrored embedded copies; a review limited to prose and contracts will miss them. [spec-governance-20261111T151745-jay-flowers]

## Record and test deviations from requirements

If a review fix introduces a behavioral bound that conflicts with a spec MUST, amend the spec delta in the same change to state the bound and its rationale, or remove the bound. [spec-governance-20261111T205002-jay-flowers] A code comment citing a “pinned advisory” or “review authorization” that appears in no spec artifact is not an auditable record of human authorization. [spec-governance-20261111T205002-jay-flowers]

In Dewey’s `dewey-distill-verify-step`, `verify.go` cited a “KV-FR-003 pinned advisory” for `maxReportedSources=50`, a cap on results from untrusted frontmatter, while the delta still said it “MUST list each source learning identity.” [spec-governance-20261111T205002-jay-flowers] If the cap stays, document why the input is untrusted and test the branch where the cap takes effect; tests that only show the cap is not reached do not verify the bounded behavior. [spec-governance-20261111T205002-jay-flowers]

## Open Conflicts

**Convention pack:** The meta-prompt pack’s MP-002/MP-013/MP-014 numbering rules call for numbered requirements, including FR identifier lines and a requirement-numbering allocation header. [spec-governance-20261105T141104-jay-flowers, spec-governance-20261107T162512-jay-flowers]

**Repository practice:** All 25 sibling deltas checked under Dewey’s `openspec/changes/`, including merged changes such as `learning-identity-collision-fix` and `doctor-synthesis-diagnostics`, used `## ADDED/MODIFIED Requirements`, `### Requirement: Name`, and `#### Scenario:` without FR identifiers or an allocation header. [spec-governance-20261105T141104-jay-flowers]

**Review handling:** When a loaded MUST rule conflicts with uniform sibling precedent, treat the per-PR finding as LOW/advisory and route the divergence to a repository-level decision rather than blocking the change, as in Dewey PR #156. [spec-governance-20261107T162512-jay-flowers]

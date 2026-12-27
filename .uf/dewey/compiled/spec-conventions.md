---
topic: spec-conventions
tier: draft
compiled_at: 2026-12-27T23:39:10Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - spec-conventions-20261107T190229-jay-flowers
  - spec-conventions-20261107T190233-jay-flowers
  - spec-conventions-20261107T190236-jay-flowers
---

# spec-conventions

## Review against the repository’s actual workflow

When a convention-pack MUST rule predates an artifact but was never adopted in the repository’s workflow, check compliance across the corpus before treating a finding as an artifact defect [spec-conventions-20261107T190229-jay-flowers]. If the corpus shows that the rule was not operationalized, treat the finding as an alignment advisory for the author to decide, not a blocking defect [spec-conventions-20261107T190229-jay-flowers, spec-conventions-20261107T190233-jay-flowers].

In `unbound-force/dewey`, the meta-prompt pack deployed on 2026-11-01 makes FR-NNN numbering mandatory for OpenSpec delta requirements: MP-002, MP-013, and MP-014 require identifiers, a per-requirement ID line, and an FR-range allocation header [spec-conventions-20261107T190229-jay-flowers, spec-conventions-20261107T190236-jay-flowers]. At PR 157 (`search-compound-terms`), 5 of 8 deltas under `openspec/changes/` lacked FR-NNN identifiers, none of the 8 had an allocation header, and the main capability specs under `openspec/specs/` used bare `### Requirement:` headings [spec-conventions-20261107T190233-jay-flowers, spec-conventions-20261107T190236-jay-flowers]. The `index-pipeline-performance` delta’s FR-100 and FR-101 show that the numbering style existed, not that the corpus had adopted it [spec-conventions-20261107T190236-jay-flowers].

## Record the deferral and fix the corpus

Retrofitting a single delta in a feature PR fragments consistency instead of establishing stable cross-references, and adding IDs without the MP-014 allocation header still leaves the delta noncompliant [spec-conventions-20261107T190229-jay-flowers, spec-conventions-20261107T190233-jay-flowers]. For Dewey deltas, classify missing FR IDs as a LOW spec-conventions advisory and record it as accepted with deferral to main-spec sync rather than fixing it in place or silently ignoring it [spec-conventions-20261107T190233-jay-flowers, spec-conventions-20261107T190236-jay-flowers]. After council APPROVE, leave the approved PR unchanged for a LOW advisory even if the edit would be exempt from re-review [spec-conventions-20261107T190229-jay-flowers].

If the repository adopts numbering, decide how to allocate FR ranges across the repository before editing individual deltas, then normalize the corpus in a dedicated alignment pass or at the delta-to-main-spec sync boundary [spec-conventions-20261107T190229-jay-flowers, spec-conventions-20261107T190233-jay-flowers, spec-conventions-20261107T190236-jay-flowers]. If the rule should not apply as written, scope it explicitly through a pack amendment or a `meta-prompt-custom.md` carve-out [spec-conventions-20261107T190229-jay-flowers, spec-conventions-20261107T190236-jay-flowers].

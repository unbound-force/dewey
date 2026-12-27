---
topic: openspec-conventions
tier: draft
compiled_at: 2026-12-27T23:34:34Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - openspec-conventions-20261107T200426-jay-flowers
  - openspec-conventions-20261107T204614-jay-flowers
  - openspec-conventions-20261111T145936-jay-flowers
  - openspec-conventions-20261111T145938-jay-flowers
---

# openspec-conventions

## Delta files and capability scope

In `unbound-force/dewey`, OpenSpec deltas are flat files at `specs/<capability>.md` inside each change directory under `openspec/changes/`. [openspec-conventions-20261107T200426-jay-flowers, openspec-conventions-20261107T204614-jay-flowers]

A capability is governed by its change deltas even before it is archived under `openspec/specs/`. [openspec-conventions-20261111T145938-jay-flowers] Before declaring `Modified Capabilities: None`, survey `openspec/changes/*/specs/`, not just `openspec/specs/`, which contains only `documentation-accuracy`, `quality-ratchet`, and `homebrew-dependency`. [openspec-conventions-20261111T145938-jay-flowers]

Use `## ADDED Requirements` for genuinely new capabilities or sections, as `doctor-synthesis-diagnostics` did for the Synthesis Layer. [openspec-conventions-20261107T200426-jay-flowers, openspec-conventions-20261107T204614-jay-flowers] See Open Conflicts for the competing conventions when a change replaces behavior but no archived baseline exists. [openspec-conventions-20261107T204614-jay-flowers, openspec-conventions-20261111T145938-jay-flowers]

## Requirement numbering

Every new delta must include a requirement-numbering allocation header and a capability-prefixed FR ID for each requirement, as codified by `MP-002`, `MP-013`, and `MP-014` in `.opencode/uf/packs/meta-prompt.md`. [openspec-conventions-20261111T145936-jay-flowers] The header records allocated ranges, ranges reserved for future changes, and the locations of sibling-capability requirements. [openspec-conventions-20261111T145936-jay-flowers]

The allocation format was established by `curator-agent-human-gates`, which allocated `CA-FR-001..008` and `KD-FR-101..103`, and `serialize-supersession-writes`, which allocated `SSW-FR-001..004` and `LTV-FR-001` and reserved `SSW-FR-005..020` and `LTV-FR-002..020`. [openspec-conventions-20261111T145936-jay-flowers] `doctor-vertex-embedding` is recorded as the first delta to carry the `MP-014` allocation header, allocating `DVE-FR-001` and reserving `002–010`; follow that example rather than the older unnumbered doctor deltas. [openspec-conventions-20261107T204614-jay-flowers]

Pre-#166 changes such as `dewey-distill` and `learning-temporal-validity` used named requirements only, which the `curator-agent-human-gates` KD allocation note describes as “names, not ids.” [openspec-conventions-20261111T145936-jay-flowers] Omitting the header and IDs undermines the registry that prevents cross-change collisions and leaves future deltas without stable requirement references; review of `explicit-supersession-in-compile` found that its 14 unnumbered requirements could not cite the SSW/LTV ranges they built on. [openspec-conventions-20261111T145936-jay-flowers]

## Doctor provider diagnostics

Mirror the Synthesis Layer's provider switch order: `ollama` or the empty string, then `vertex`, then `openai-compatible`, then the default branch. [openspec-conventions-20261107T204614-jay-flowers] For Vertex, validate configuration completeness through the provider factory: `embed.NewEmbedderFromConfig` and `llm.NewSynthesizerFromConfig` make no network calls at construction, and `NewVertexEmbedder` only builds an `http.Client` and sets a lazy `tokenFn`. [openspec-conventions-20261107T204614-jay-flowers]

## Open Conflicts

**Behavior replacements without an archived baseline — repository review convention.** Put the replacement under `## MODIFIED Requirements` and use a `Previously:` paragraph to identify the contract being replaced, even when no main spec exists. [openspec-conventions-20261107T200426-jay-flowers, openspec-conventions-20261107T204614-jay-flowers] Precedents include `ollama-host-fallback` for “dewey doctor endpoint resolution,” the MODIFIED-only deltas in `fix-chunk-overflow`, `fix-web-link-extraction`, `fix-dewey-gitignore`, `fix-relative-source-paths`, and `doctor-ux-improvement`, and `doctor-vertex-embedding`, whose `DVE-FR-001` replaced `spec-017`'s `FR-017` behavior in which Vertex shared Ollama in the existing Embedding Layer. [openspec-conventions-20261107T200426-jay-flowers, openspec-conventions-20261107T204614-jay-flowers] Under this convention, architect reviewers should not flag `MODIFIED` for a behavior fix as a delta-structure defect. [openspec-conventions-20261107T204614-jay-flowers]

**Behavior replacements without an archived baseline — archive constraint.** The KD allocation note in `curator-agent-human-gates` documents that archiving refuses `MODIFIED` when no main spec exists; a change that alters an unarchived capability must instead carry its own delta under `## ADDED Requirements`, using the capability's reserved FR range. [openspec-conventions-20261111T145938-jay-flowers] For `knowledge-distillation`, `KD-FR-101..103` already govern `/dewey-distill` gate questions and the pending “Gated Distill Workflow” requirement, while `KD-FR-104..199` are reserved for future distill changes. [openspec-conventions-20261111T145938-jay-flowers]

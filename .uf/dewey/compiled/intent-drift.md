---
topic: intent-drift
tier: draft
compiled_at: 2026-12-27T23:33:32Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - intent-drift-20261108T233353-jay-flowers
  - intent-drift-20261110T175843-jay-flowers
  - intent-drift-20261111T020806-jay-flowers
---

# intent-drift

## Audit shared helpers before declaring non-goals

Before limiting a tool contract change to a subset of tools, audit every call site of the shared helper and verify what metadata each sibling tool already returns [intent-drift-20261108T233353-jay-flowers, intent-drift-20261110T175843-jay-flowers].

In dewey’s validity-aware retrieval change (#148 / PR #160), `semantic_search`, `similar`, and `semantic_search_filtered` all called `toSemanticResults` in `tools/semantic.go` [intent-drift-20261110T175843-jay-flowers]. Adding validity and `as_of` enrichment in that helper for the two search tools also extended the `similar` output contract, even though the proposal declared enrichment of `similar` a non-goal [intent-drift-20261108T233353-jay-flowers, intent-drift-20261110T175843-jay-flowers]. The non-goal rested on the mistaken assumption that `similar` returned block hits without page metadata; the shared helper already supplied `tier`, `category`, and `created_at` [intent-drift-20261108T233353-jay-flowers, intent-drift-20261110T175843-jay-flowers].

When this mismatch surfaces, prefer updating the spec to document the delivered shared behavior and adding a test that pins it over introducing a flag solely to suppress provenance metadata [intent-drift-20261110T175843-jay-flowers].

## Keep the impact list accurate when extracting helpers

An explicit production-file list in an OpenSpec proposal becomes inaccurate when implementation requires extracting a helper in an unlisted file, even if the extraction is justified by reuse [intent-drift-20261111T020806-jay-flowers]. In dewey PR #187 (`curator-agent-human-gates`), the gate tool needed frontmatter parsing, so `splitFrontmatter` was extracted from `parseLearningFrontmatter` in `main.go`, which the proposal’s production-code impact list omitted [intent-drift-20261111T020806-jay-flowers]. The extraction also changed learning re-ingestion behavior around BOM tolerance and strict checking of the leading delimiter, without tests to pin either behavior [intent-drift-20261111T020806-jay-flowers]. Guard review classified the inaccurate impact record as MEDIUM and non-blocking [intent-drift-20261111T020806-jay-flowers].

When a helper extraction emerges during implementation, update the change record in the same increment and add tests that pin any new parsing tolerances or stricter checks, because existing callers inherit those changes silently [intent-drift-20261111T020806-jay-flowers].

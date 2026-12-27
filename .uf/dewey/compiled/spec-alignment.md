---
topic: spec-alignment
tier: draft
compiled_at: 2026-12-27T23:38:37Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - spec-alignment-20261109T014226-jay-flowers
  - spec-alignment-20261109T014227-jay-flowers
  - spec-alignment-20261109T014230-jay-flowers
---

# spec-alignment

## Keep record eligibility separate from entry filtering

In dewey PR #159, the OpenSpec delta required lint to check every learning with a valid hex `as_of` pin whose validity was neither superseded nor historical, and to report `anchor_missing` for an unknown pin even when the learning had no checkable evidence entries. [spec-alignment-20261109T014226-jay-flowers, spec-alignment-20261109T014230-jay-flowers]

To avoid a Git subprocess when there were no checkable anchors, `learningAnchors` returned `ok = len(paths) > 0`, effectively adding a requirement for at least one same-repo `<repo>:<path>` locator. [spec-alignment-20261109T014226-jay-flowers, spec-alignment-20261109T014227-jay-flowers] As a result, otherwise eligible learnings citing only `repo#<n>`, `session:`, `learning/`, or other-repo locators silently skipped pin verification and never produced the required finding for an unknown pin. [spec-alignment-20261109T014226-jay-flowers]

During review, identify the subject of each MUST: a rule excluding certain entries does not make a record ineligible just because all its entries are excluded. [spec-alignment-20261109T014227-jay-flowers] Give each spec-stated record eligibility condition a traceable gate, and enumerate checkable entries separately so an empty list cannot suppress a record-level check. [spec-alignment-20261109T014226-jay-flowers, spec-alignment-20261109T014230-jay-flowers] For each eligibility gate, test a record that meets the stated conditions but has zero checkable entries; in this case, assert that an unknown pin still produces `anchor_missing`. [spec-alignment-20261109T014230-jay-flowers]

## Reconcile behavior and contract in the same change

If an optimization would add an eligibility condition, write that condition into the OpenSpec delta before implementing it or drop it; hiding it in a composite return value makes the narrower behavior easy to miss in scenario review. [spec-alignment-20261109T014226-jay-flowers] PR #159 shipped code that disagreed with its spec delta, design, and README. [spec-alignment-20261109T014226-jay-flowers] When narrowing a MUST, reconcile the spec delta, design decision, proposal’s not-checked list, and README in the same change, because the delta becomes the archived contract of record. [spec-alignment-20261109T014230-jay-flowers]

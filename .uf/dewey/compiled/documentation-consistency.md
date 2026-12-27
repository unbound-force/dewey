---
topic: documentation-consistency
tier: draft
compiled_at: 2026-12-27T23:31:01Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-consistency-20261104T173149-jay-flowers
  - documentation-consistency-20261107T201349-jay-flowers
  - documentation-consistency-20261111T211218-jay-flowers
---

# documentation-consistency

## Verify quoted error strings against code

When documentation quotes an error string that code treats as a contract, verify the wording against the emitting format string rather than paraphrasing it [documentation-consistency-20261104T173149-jay-flowers].

In dewey PR 145, the promote-ladder documentation pass changed the README’s store-failure quote from `failed to look up page '<name>'` to `failed to resolve page '<name>'`, but `tools/promote.go:142` still emits the former, and its comment identifies error strings as the handler’s contract [documentation-consistency-20261104T173149-jay-flowers]. For every quoted error literal added in a documentation diff, grep the emitting package for the exact wording and flag any quote with no source match as a contract misquote [documentation-consistency-20261104T173149-jay-flowers].

## Update repeated lists in both prose and specs

When review feedback asks you to revise a repeated list—for example, to mark it as illustrative, add a missing member, or clarify the blast radius—grep the entire change directory and repository documentation for every occurrence before editing [documentation-consistency-20261107T201349-jay-flowers].

In an OpenSpec change, check `proposal.md`, `design.md`, `README` and `AGENTS` files, and the capability delta spec under `specs/` [documentation-consistency-20261107T201349-jay-flowers]. The delta spec is the artifact of record that syncs to the main specs on archive, so fixing only the prose can leave stale wording in the canonical requirement after the change is archived [documentation-consistency-20261107T201349-jay-flowers].

## Match output guarantees to regression coverage

Scope claims of “byte-identical output” to the exact configurations that regression tests compare [documentation-consistency-20261111T211218-jay-flowers]. Tests that compare only passing cases do not establish byte identity for refusal cases, where the reason text may have legitimately changed—for example, when tighter fail-closed behavior changes configuration-resolution error messages [documentation-consistency-20261111T211218-jay-flowers].

State only what the tests establish, such as “same verdict and output shape” or “no additional lines printed,” or extend the byte-for-byte comparison to the refusal cases before claiming byte identity for them [documentation-consistency-20261111T211218-jay-flowers].

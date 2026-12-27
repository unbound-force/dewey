---
topic: input-validation
tier: draft
compiled_at: 2026-12-27T23:33:19Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - input-validation-20261109T011407-jay-flowers
  - input-validation-20261109T011412-jay-flowers
  - input-validation-20261110T190945-jay-flowers
---

# input-validation

## Revalidate collections at trust boundaries

Writer-side validation does not protect consumers when a second ingestion path can bypass it, so revalidate collection shape and cardinality at each trust boundary [input-validation-20261109T011407-jay-flowers, input-validation-20261109T011412-jay-flowers].

In Dewey, `store_learning` uses `normalizeEvidence` in `tools/learning_temporal.go` to cap evidence at 50 locators of at most 512 runes each [input-validation-20261109T011407-jay-flowers]. Startup `reIngestLearnings` in `main.go` checks identity with `ValidLearningIdentity` and forces the tier to draft, but copies the evidence from learning-file frontmatter verbatim without enforcing the cap [input-validation-20261109T011412-jay-flowers]. The code explicitly treats learning files as untrusted because they may be git-synced [input-validation-20261109T011407-jay-flowers].

The lint anchor check spawns two Git subprocesses per locator, so the write API’s cap did not bound the work triggered by forged, re-ingested learnings (PR 159, item 6) [input-validation-20261109T011407-jay-flowers, input-validation-20261109T011412-jay-flowers]. Before starting per-locator work, enforce the same 50-locator cap and skip out-of-contract evidence, just as the check skips non-hex `as_of` pins [input-validation-20261109T011412-jay-flowers].

## Reject invalid closed-enum filters

An exact-match MCP filter over a closed enum can return an empty result for an unknown or wrong-case value, making a caller typo indistinguishable from a valid query with no matches [input-validation-20261110T190945-jay-flowers]. Dewey’s `validity` filter in PR #160 illustrates the problem: `store_learning` already validates writes against a four-value enum, so the filter should validate input at the tool boundary and name the accepted values in its error [input-validation-20261110T190945-jay-flowers]. Do not impose a closed enum on the tier filter merely because it also uses exact matching; its documentation deliberately leaves the value space open-ended [input-validation-20261110T190945-jay-flowers].

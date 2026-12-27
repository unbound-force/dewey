---
topic: spec-authoring
tier: draft
compiled_at: 2026-12-27T23:38:50Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - spec-authoring-20261102T203736-jay-flowers
  - spec-authoring-20261107T201347-jay-flowers
  - spec-authoring-20261107T201451-jay-flowers
  - spec-authoring-20261107T201457-jay-flowers
  - spec-authoring-20261110T235115-jay-flowers
  - spec-authoring-20261110T235121-jay-flowers
  - spec-authoring-20261111T145044-jay-flowers
  - spec-authoring-20261111T145056-jay-flowers
  - spec-authoring-20261111T145057-jay-flowers
  - spec-authoring-20261111T145118-jay-flowers
  - spec-authoring-20261111T145941-jay-flowers
---

# spec-authoring

## Define scope by behavior, not by examples

When a behavior change applies at a shared interface, define the blast radius as every caller of that interface and introduce named consumers with “including” so the list is clearly illustrative. [spec-authoring-20261107T201451-jay-flowers] In dewey PR #163, recognizing `journal_range` as a caller of the `GetPage`/`GetPageBlocksTree` seam forced edits to README, AGENTS.md, proposal.md, and design.md, but the capability delta’s non-exhaustive wording needed no change. [spec-authoring-20261107T201451-jay-flowers]

When a requirement promises coverage for every candidate, name a canonical selector and state the coverage invariant it must satisfy; allow an alternative only when it demonstrably covers the same set. [spec-authoring-20261111T145057-jay-flowers] An unqualified choice between selectors leaves routing to the implementer: a namespace-prefix match can miss `knowledge/` pages that match only through their tag property. [spec-authoring-20261111T145057-jay-flowers]

Assert write destinations per tool: use the fixed path where it is fixed and the configured destination where it is configurable. [spec-authoring-20261110T235115-jay-flowers] The `path` field in `knowledge-stores.yaml` defaults to `.uf/dewey/knowledge/{name}` but accepts other locations, so neither a spec scenario nor an agent-body policy should promise that writes always stay under `.uf/dewey/`. [spec-authoring-20261110T235115-jay-flowers]

## Specify the error payload

If every entry must carry an enum result but a failed pass must not report any entry as verified, specify which fields partial entries retain, whether verdicts are removed or rewritten, and what the failure scenario must assert to rule out false verification. [spec-authoring-20261111T145044-jay-flowers, spec-authoring-20261111T145056-jay-flowers] Saying partial entries “ride along as context only” leaves implementers and test authors to choose among preserving verdicts, omitting them, and replacing them. [spec-authoring-20261111T145044-jay-flowers, spec-authoring-20261111T145056-jay-flowers] In dewey-distill-verify-step, the contract satisfying KV-FR-002, KV-FR-004, and the “No false clean” scenario should have explicitly said that partial candidates retain a result of `skipped` with a pass-failure reason. [spec-authoring-20261111T145044-jay-flowers]

## Make documentation tasks findable and complete

When adding a value to a documented list, pair named update sections with a grep sweep for variants of the concept across affected files. [spec-authoring-20261102T203736-jay-flowers] In `specs/017-openai-compatible-providers`, T039 and T040 named the right provider-configuration sections but missed seven mentions across README.md and AGENTS.md, including overview prose, the doctor command description, architecture listings, and guardrails. [spec-authoring-20261102T203736-jay-flowers]

In `tasks.md`, identify edits by recognizable anchor text rather than line number alone, and re-read any cited location against the current file during review. [spec-authoring-20261111T145118-jay-flowers] In issue #151, task 4.1 pointed to README line 765 for the pipeline description at line 763; the drift obscured the need to add `verify_candidates` to the allowlist under CA-FR-009 and to update “50 tools across 15 categories” to 51 tools across 16 categories. [spec-authoring-20261111T145118-jay-flowers]

When an OpenSpec change reverses behavior pinned by a Complete Speckit spec, name the superseded requirements by number in the delta and add tasks to update or annotate the affected `contracts/` files. [spec-authoring-20261111T145941-jay-flowers] The Documentation Validation Gate in AGENTS.md explicitly covers spec artifacts under `specs/`, so updating README and AGENTS.md alone is not enough. [spec-authoring-20261111T145941-jay-flowers] For example, reversing the “newer wins” decision-merge policy in `013-knowledge-compile` requires superseding FR-008 and reconciling the tool description in `contracts/compile-tool.md` and the verbatim lint remediation in `contracts/lint-tool.md`. [spec-authoring-20261111T145941-jay-flowers]

## Verify citations and rerun checks after edits

Check repository citations against the working tree before writing them, and verify review findings that dispute those citations before acting on them. [spec-authoring-20261110T235121-jay-flowers] In curator-agent-human-gates, a reviewer without working-tree access disputed design D2’s ordering precedent, but `.opencode/opencode.json:6` contained `agent.autonomy.permission.external_directory` with the cited deny-first, allow-last ordering. [spec-authoring-20261110T235121-jay-flowers]

After moving or reflowing spec prose, including during feedback fixes, run `grep -E '^.{73,}$'` over the change directory before requesting another review and rewrap hits on changed lines to meet MP-004’s 72-character ceiling. [spec-authoring-20261107T201347-jay-flowers, spec-authoring-20261107T201457-jay-flowers] Leave pre-existing long lines outside the review scope; in dewey PR #163, the feedback fixes themselves introduced 73–74 character lines in proposal.md and design.md that required a follow-up rewrap. [spec-authoring-20261107T201457-jay-flowers]

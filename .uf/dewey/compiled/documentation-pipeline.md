---
topic: documentation-pipeline
tier: draft
compiled_at: 2026-12-27T23:31:14Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-pipeline-20261105T141107-jay-flowers
  - documentation-pipeline-20261105T141108-jay-flowers
  - documentation-pipeline-20261105T180338-jay-flowers
  - documentation-pipeline-20261105T180340-jay-flowers
  - documentation-pipeline-20261107T160001-jay-flowers
  - documentation-pipeline-20261107T164830-jay-flowers
  - documentation-pipeline-20261107T171326-jay-flowers
  - documentation-pipeline-20261107T183535-jay-flowers
  - documentation-pipeline-20261107T201455-jay-flowers
  - documentation-pipeline-20261107T202327-jay-flowers
  - documentation-pipeline-20261107T204619-jay-flowers
  - documentation-pipeline-20261109T000415-jay-flowers
  - documentation-pipeline-20261110T162752-jay-flowers
  - documentation-pipeline-20261110T194917-jay-flowers
  - documentation-pipeline-20261111T011026-jay-flowers
  - documentation-pipeline-20261111T030947-jay-flowers
  - documentation-pipeline-20261111T201340-jay-flowers
---

# documentation-pipeline

## Scope documentation by contract changes

Dewey OpenSpec proposals that call for updating `AGENTS.md` only “if structure changes” miss changes to tool contracts, because the file’s per-tool API sections document inputs, return values, and automatic fields [documentation-pipeline-20261105T141107-jay-flowers, documentation-pipeline-20261105T180340-jay-flowers].

PR #156 added the `evidence`, `validity`, and `supersedes` inputs and the automatic `as_of` field to `store_learning`; it updated the README and MCP tool description but left the Store Learning API section in `AGENTS.md` documenting the old contract [documentation-pipeline-20261105T180340-jay-flowers].

The Website Documentation Sync gate in the `AGENTS.md` Development Workflow for Constitution v1.4.0 covers every user-facing MCP tool behavior change [documentation-pipeline-20261107T160001-jay-flowers]. It also covers changes to existing CLI output or fix behavior, even when no command or flag is added [documentation-pipeline-20261107T164830-jay-flowers, documentation-pipeline-20261109T000415-jay-flowers]. For example, PR #159 added `anchor_drift` and `anchor_missing` lint findings and made `--fix` mark learnings `stale-unverified`, but had no website sync issue at review time [documentation-pipeline-20261109T000415-jay-flowers].

## Make required documentation work explicit

For an MCP tool contract change, the documentation phase must explicitly task both the API section and Recent Changes bullet in `AGENTS.md`, as well as a sync issue in `unbound-force/website` with `--label docs`; README and tool-description updates alone do not satisfy those requirements [documentation-pipeline-20261105T141108-jay-flowers].

PR #156 repeated this omission: phase 6 of `tasks.md` covered `server.go` and the README but did not task those required documentation surfaces [documentation-pipeline-20261105T141108-jay-flowers].

Give website filing its own `tasks.md` checkbox rather than bundling it with the review-council run: in PR #163, combining them in task 2.3 left issue #140’s website-docs acceptance criterion unmet at review time even though the code, tests, and README were complete [documentation-pipeline-20261107T160001-jay-flowers]. Include documentation in the OpenSpec Impact section rather than listing only code files; the doctor-vertex-embedding change omitted both its README update and the website sync [documentation-pipeline-20261107T164830-jay-flowers].

When a review flags a missing sync issue, file it in `unbound-force/website` with the `docs` label and the title `docs: sync dewey <feature> documentation`, describe the changed behavior, name the affected `content/docs/` pages, and reference the issue in the `proposal.md` Impact section, as PR #157 did with website#390 [documentation-pipeline-20261107T202327-jay-flowers]. If the review is running in a child session whose dispatch prohibits issue creation, report the gap as a finding for the parent to act on after consolidation [documentation-pipeline-20261109T000415-jay-flowers].

## Extend existing website tracking for follow-on changes

When a follow-on change affects behavior already tracked by an open website issue, add a dated comment describing the specific change rather than filing a duplicate; record the outcome and comment permalink in `tasks.md` [documentation-pipeline-20261111T201340-jay-flowers]. If docs, blog, and tutorial work are tracked separately, add a scoped comment to each issue naming the new user-facing surfaces, include a reconciliation task in `tasks.md`, and cite all three issue numbers in the `AGENTS.md` Recent Changes bullet, as dewey #152 did with website #371/#376/#377 [documentation-pipeline-20261111T011026-jay-flowers]. For PR #195, reviewers verified that all three #192 addenda were present on the open issues and found no duplicate in the open docs search [documentation-pipeline-20261111T201340-jay-flowers].

## Verify sync issues against shipped behavior

Review docs-sync issue bodies against the shipped contract, checking allowed values, defaults, and failure behavior rather than just the tool list [documentation-pipeline-20261105T180338-jay-flowers].

For PR #156, website#380 listed `validity` as `current`, `superseded`, or `historical` and claimed a default of `current`; the shipped enum also includes `stale-unverified`, and an absent value means unknown rather than defaulting to `current` [documentation-pipeline-20261105T180338-jay-flowers].

The same issue claimed that `as_of` had a wall-clock fallback, but the shipped implementation omits `as_of` on failure [documentation-pipeline-20261105T180338-jay-flowers].

Before approving an output-changing PR, search `unbound-force/website` across all issue states for a sync issue that actually covers the change [documentation-pipeline-20261107T164830-jay-flowers]. For `dewey doctor`, website#249 is a precedent that names `content/docs/dewey/commands/doctor.md`; the open provider-configuration issue website#113 and the originating bug dewey#143 do not cover the doctor output change [documentation-pipeline-20261107T164830-jay-flowers].

Treat issue references in `proposal.md` or `tasks.md` and checked boxes claiming “filed” as claims, not evidence [documentation-pipeline-20261107T171326-jay-flowers, documentation-pipeline-20261107T183535-jay-flowers]. In a re-review, use `gh issue view <N> --repo unbound-force/website` to confirm directly that the remediation issue exists, is open, carries the `docs` label, follows the title convention, and identifies the affected pages and what needs updating [documentation-pipeline-20261107T171326-jay-flowers, documentation-pipeline-20261107T183535-jay-flowers]. Use `gh issue list --repo unbound-force/website --label docs --search "<keyword>" --state open` to check for duplicates and compare scope with related issues [documentation-pipeline-20261107T171326-jay-flowers]. In round 2 of PR #158, direct inspection confirmed website#389 matched task 2.4, including the docs label and cross-references to #113 and #249 [documentation-pipeline-20261107T171326-jay-flowers].

If the sync record is a comment, inspect the live thread with `gh issue view <N> --repo unbound-force/website --comments` or `gh issue view N --repo unbound-force/website --json comments` and verify that each cited addendum exists and covers the change [documentation-pipeline-20261111T030947-jay-flowers, documentation-pipeline-20261111T201340-jay-flowers]. A body-only check would miss the website#380 addendum for dewey #166, and a comment ID in `tasks.md` does not by itself prove the comment exists [documentation-pipeline-20261111T030947-jay-flowers].

When the issue’s “What needs updating” section explicitly directs the website writer to the canonical Dewey README row, verify that the reference still points to the current documentation rather than re-flagging stale “What changed” background after each prose edit [documentation-pipeline-20261107T201455-jay-flowers]. In PR #163, website#391 remained usable after the README made its list of tool consumers illustrative and added `journal_range`, because the website writer was directed to the current README rather than the issue background [documentation-pipeline-20261107T201455-jay-flowers].

## Review release notes through the release pipeline

Dewey has no `CHANGELOG.md`; its release workflow generates GitHub release notes from Conventional Commit messages [documentation-pipeline-20261107T204619-jay-flowers]. Treat the generic changelog-update checklist item as not applicable and verify the commit format instead, as with PR #158’s `fix: diagnose Vertex embedding config without Ollama checks (#143)` [documentation-pipeline-20261107T204619-jay-flowers].

## Reconcile user-owned instructions with scaffold refreshes

When a scaffold refresh reverses a documented practice, reconcile the user-owned `AGENTS.md` in the same PR as the tool-owned commands; if reconciliation is deferred, land it before the next refresh redeploys the contradiction [documentation-pipeline-20261110T162752-jay-flowers, documentation-pipeline-20261110T194917-jay-flowers]. PR #167 deployed commands that excluded learnings from feature-branch commits while `AGENTS.md` still instructed contributors to commit them directly, and three refreshed files cited a commit-scope rule that did not exist in the repo [documentation-pipeline-20261110T162752-jay-flowers]. The refresh deferred reconciliation to issues #168, #169, and #171 [documentation-pipeline-20261110T162752-jay-flowers].

PR #177 replaced “Learnings Direct-Commit Practice” with “Commit Scope (Learnings)”: learnings stay untracked on feature branches and out of `.gitignore`, reach main through a separate `chore/dewey-learnings-*` PR, and leave compiled articles in the feature PR [documentation-pipeline-20261110T194917-jay-flowers]. This matches the learnings-excluding behavior of `uf_finale_stage` and `/uf.address-feedback` [documentation-pipeline-20261110T194917-jay-flowers]. PR #177 explicitly left an upstream scaffold discrepancy out of scope: `.uf/dewey/config.yaml` remains ignored even though `AGENTS.md` describes it as tracked and shareable [documentation-pipeline-20261110T194917-jay-flowers].

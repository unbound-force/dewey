---
topic: uf-unleash
tier: draft
compiled_at: 2026-12-28T08:57:46Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - uf-unleash-20261111T202624-jay-flowers
  - uf-unleash-20261111T205132-jay-flowers
  - uf-unleash-20261111T205136-jay-flowers
  - uf-unleash-20261115T011846-jay-flowers
  - uf-unleash-20261115T011848-jay-flowers
  - uf-unleash-20261116T003741-jay-flowers
  - uf-unleash-20261118T234713-jay-flowers
  - uf-unleash-20261118T234717-jay-flowers
  - uf-unleash-20261119T003648-jay-flowers
  - uf-unleash-20261119T004428-jay-flowers
  - uf-unleash-20261119T004430-jay-flowers
  - uf-unleash-20261119T004432-jay-flowers
  - uf-unleash-20261119T004435-jay-flowers
  - uf-unleash-20261119T004436-jay-flowers
---

# uf-unleash

## Delegation in nested sessions

The Task tool cannot spawn another subagent when the `/uf.unleash` orchestrator is already at subagent depth 1; it returns “Subagent depth limit reached (1)” for both `[P]` implementation tasks and agents such as gaze-reporter. [uf-unleash-20261111T205136-jay-flowers, uf-unleash-20261119T004430-jay-flowers, uf-unleash-20261118T234713-jay-flowers]

- **Use sequential delegation when isolation is not worth the overhead.** Run `[P]` tasks through sequential `uf_delegate_command` calls rather than creating worktrees just to clean them up afterward. [uf-unleash-20261111T205136-jay-flowers]
- **Use isolated worktrees when concurrency is worthwhile.** Create one forge worktree per task at the current HEAD with `replicator_forge_worktree_create`, reserve files exclusively through comms, and pin each concurrent `uf_delegate_command` child to its worktree path in the prompt; workers touch only their reserved files and never edit `tasks.md`. [uf-unleash-20261119T004430-jay-flowers] Cherry-pick the results with `replicator_forge_worktree_merge`, run `scan_conflict_markers` on the merged files, clean up the worktrees with `cleanup_all`, and have the orchestrator mark and commit the checkbox flips; this worked for both two- and three-child batches in dewey#224. [uf-unleash-20261119T004430-jay-flowers]

Prompt-only delegation without a pack or model can fall through the model-matrix classifier and select an unreachable endpoint such as `models.corp.redhat.com`, producing “Cannot connect to API.” [uf-unleash-20261111T205136-jay-flowers, uf-unleash-20261115T011848-jay-flowers] Use `pack: "go"` for Go work or pass an explicit working host model, such as `enmaas/rits/zai-org/glm-5-3`, for non-Go work; the explicit `model` takes precedence over matrix resolution. [uf-unleash-20261111T205136-jay-flowers, uf-unleash-20261115T011848-jay-flowers]

## Timeout budgets and recovery

The default 600-second `uf_delegate_command` wall clock is too short for many test-heavy tasks, including substantial table-driven test authoring followed by package tests and fix batches that run the full `-race` suite. [uf-unleash-20261111T205136-jay-flowers, uf-unleash-20261119T004428-jay-flowers, uf-unleash-20261111T202624-jay-flowers] Set an explicit timeout: `1200000` ms with a leaner verification scope worked as a redispatch strategy, and `1_800_000` ms is the prompt-only maximum and the recommended budget for substantial test-writing delegations. [uf-unleash-20261111T205136-jay-flowers, uf-unleash-20261119T004428-jay-flowers] Full dewey CI parity takes about 16 minutes, so either budget for it explicitly or run it at the orchestrator; Gaze alone exceeds 10 minutes and was run under `nohup` with exit-code polling to get around the bash tool’s 120-second default timeout. [uf-unleash-20261118T234717-jay-flowers]

**Inspect the tree before retrying.** A retryable timeout with `child_active: true` can mean the edits landed and only the final report was cut off; a timeout with no retry provenance does not imply that the working tree is empty. [uf-unleash-20261111T202624-jay-flowers, uf-unleash-20261118T234717-jay-flowers] Run `git status`, inspect `git diff`, and build before deciding whether to discard anything; for a fix batch, grep for each expected fix and run the targeted test subset. [uf-unleash-20261116T003741-jay-flowers, uf-unleash-20261111T202624-jay-flowers] If the work is complete, run the applicable phase gates directly and mark the task complete once green rather than redelegating; on dewey #191 all six fixes and six new tests survived the timeout. [uf-unleash-20261118T234717-jay-flowers, uf-unleash-20261111T202624-jay-flowers] A prior CI result can satisfy a later checkpoint when the exact CI commands ran on byte-identical Go code and that parity is re-verified at the checkpoint. [uf-unleash-20261118T234717-jay-flowers]

If the work is partial, redispatch with a longer timeout and resume context that names the modified files, explains what landed, and specifies exactly which implementation, audit, or verification work remains. [uf-unleash-20261116T003741-jay-flowers, uf-unleash-20261119T004428-jay-flowers] This also applies after a long timeout: the 30-minute T048 run left a compiling tree, and a focused retry completed the remaining audit work without restarting. [uf-unleash-20261116T003741-jay-flowers]

## Spec changes and task bookkeeping

Amend `tasks.md` in the same edit as any mid-implementation delta-spec amendment: compare the `#### Scenario:` headings against the named tests in the task list and make sure every heading maps to a task before continuing. [uf-unleash-20261119T003648-jay-flowers] The drifted-tier scenario added to LR-FR-001 was implemented correctly but had no named test, so the coverage gap surfaced in code review and cost a fix iteration. [uf-unleash-20261119T003648-jay-flowers]

Call `mark_task_complete` sequentially, one call per message round, even when implementation ran in parallel. [uf-unleash-20261111T205132-jay-flowers, uf-unleash-20261119T004430-jay-flowers] The tool rewrites byte slices of the shared `tasks.md` without cross-call locking, so parallel calls can silently overwrite earlier checkbox flips. [uf-unleash-20261111T205132-jay-flowers] If a checkbox-only commit has fewer insertions or deletions than the number of tasks marked, compare the actual checkboxes with the commit diff and recover any missing flips. [uf-unleash-20261111T205132-jay-flowers]

## Phase gates

Gaze’s CRAPload limit is inclusive: 48/48 passed, and adding coverage for newly introduced pure helpers brought the next reading down to 47/48. [uf-unleash-20261119T004435-jay-flowers] If missing coverage is what drives a change-caused breach, write the tests rather than refactoring production code solely to lower the score. [uf-unleash-20261119T004435-jay-flowers]

For pre-existing lint debt, establish a baseline once by running the same lint command in a detached merge-base worktree and comparing the failure lists. [uf-unleash-20261119T004436-jay-flowers] At later checkpoints, carry the pre-existing classification forward when the failure count and affected file set match; reclassify only when the inventory changes. [uf-unleash-20261119T004436-jay-flowers]

## Review capture, reporting, and finalization

Before dispatching reviewers, compare the `capture_review_diff` files array with `git status --short`: the tool includes untracked files only under the feature directory, and the quick tier has no feature directory. [uf-unleash-20261115T011846-jay-flowers] For an omitted new file, run `git add -N <path>` and recapture once; intent-to-add exposes the file to tracked diff assembly without committing it, and the finale’s staging sweep completes the add. [uf-unleash-20261115T011846-jay-flowers]

When the depth limit blocks the review council’s informational Phase 1b gaze-reporter, continue with fresh Gaze CLI data rather than blocking review: reuse the pre-flight threshold data or run `gaze crap` and `gaze quality` directly, and note the substitution in the checkpoint and dispatch `review_context`. [uf-unleash-20261111T205136-jay-flowers, uf-unleash-20261115T011848-jay-flowers, uf-unleash-20261118T234713-jay-flowers] To compose the report from JSON, use the summary metrics, quadrant counts, and worst functions, then filter the top-level `scores` entries—not `functions`—by file suffix and function-name substring to extract CRAP and coverage for changed functions. [uf-unleash-20261118T234713-jay-flowers]

To finalize a review dispatch with `consolidate_dispatch`, pass provenance (`branch`, `commit`, `workflow_id`) without `detail: "summary"`; the combination is rejected, while provenance alone invokes `finalize_review_dispatch` and returns the compact result. [uf-unleash-20261119T004432-jay-flowers] If `review_verdict` is `ESCALATED`, use `operation_verdict` as the verdict of record. [uf-unleash-20261119T004432-jay-flowers]

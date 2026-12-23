---
description: >
  Execute a prioritized work plan through the full Unbound
  Force pipeline. Each work item is executed through two
  uf_delegate_command delegations (/uf.unleash, then
  /uf.finale) with paused-exit handling, one unconditional
  relay_spec_review_gate call after every /uf.unleash
  return, and per-item todowrite tracking.
---
<!-- scaffolded by uf vdev -->

# Command: /uf.run-pipeline-plan

## User Input

```text
$ARGUMENTS
```

## Description

Orchestrate a prioritized work plan through the full
Unbound Force pipeline. Each work item is executed
through two sequential `uf_delegate_command`
delegations:

1. **Delegation 1** (`/uf.unleash`): delegated with
   `command_path: ".opencode/commands/uf.unleash.md"`
   and a prompt carrying the work item's description
   and issue reference(s). The child session resolves
   the issue, routes the workflow tier, runs the
   tier's entry command, and executes the pipeline
   through the demo step.
2. **Delegation 2** (`/uf.finale`): delegated with
   `command_path: ".opencode/commands/uf.finale.md"` and
   a prompt carrying the work item's context, only after
   the demo completes. In attended runs, the child
   session drives staging and commit preparation, then
   hands off at its commit-approval gate; the human
   completes the finale interactively. In unattended
   runs (question gates answered automatically), the
   child completes the finale itself.

`/uf.unleash` paused exits are recognized, relayed
verbatim, and block the work item. After every
`/uf.unleash` return the orchestrator makes one
unconditional `relay_spec_review_gate` call; a held
spec-review gate blocks the item until the human records
per-finding decisions. Progress is tracked per item via
`todowrite`.

Supports two input modes: a plan file path or space-
separated GitHub issue references (`#NNN` or URLs).

## Usage

```
/uf.run-pipeline-plan sprint-42.md
/uf.run-pipeline-plan #123 #456 #789
/uf.run-pipeline-plan https://github.com/unbound-force/unbound-force/issues/42 #99
```

## Instructions

<protect>

> **SESSION-RESUME GUARD**: When resuming after context
> compression or a session restart, re-read this entire
> template before continuing. Compressed context summaries
> MUST NOT determine item completion. Only `todowrite`
> entries and disk state (branches, spec artifacts, PRs)
> are authoritative for resumability.

### Execution Checklist

Maintain this checklist using the `todowrite` tool: one
entry per work item. Entry completion follows the rule
in the Tracking section.

### Phase 0 — Input Resolution and Confirmation

Phase 0 runs in the orchestrator context (no subagents).

1. **Detect input type**: Determine whether `$ARGUMENTS`
   is an existing file path.
   - File path: PROCEED to the Parse Plan File step.
   - Otherwise: PROCEED to the Resolve Issue Metadata
     step. Treat the input as space-separated GitHub
     issue references (`#NNN` or full GitHub URLs).

2. **Resolve issue metadata** (issue-ref input only):
   For each issue reference, run:

   ```bash
   gh issue view <N> --json title,body,number
   ```

   **On failure**: STOP and report the `gh` error.
   From each issue, record a kebab-case change name
   (from the title) and a one-line description (from
   the body).

3. **Parse plan file** (file input only): Read the plan
   file line by line. Each numbered item MUST carry the
   fields defined in the Plan File Contract.

4. **Flag non-mechanical items**: ASK the human to
   resolve every item tagged `[INVESTIGATION]` or
   `[POLICY]`.

   | Resolution | Meaning |
   |---|---|
   | remove | Drop the item from this run |
   | convert to mechanical | Rewrite the item as a mechanical work item |
   | defer | Postpone the item to a later plan |

   **On failure**: none (the question tool blocks until
   answered). The pipeline MUST NOT auto-execute flagged
   items.

5. **Present work-item table**: ASK the human to confirm
   the full ordered work-item list. Include issue refs,
   change names, and descriptions.
   - Plan-file input: group items as the plan file
     defines.
   - Bare issue list: ASK how to group issues into work
     items (default: one PR per issue).

   **On failure**: none (the question tool blocks until
   answered). The pipeline MUST NOT PROCEED before the
   human confirms.

**Sibling repository references**: Before filesystem or
web search for cross-repo reference material, check
`.uf/sibling-repos.yaml`. When the repo declares siblings,
use `acquire_sibling_evidence` (or read the in-repo
`.uf/sibling-clones/<name>/` or `.uf/sibling-cache/<name>/`
copies) for their contract files. NEVER read sibling
repositories from outside-workspace paths — out-of-workspace
reads trigger permission asks that wedge parented child
sessions (see Direct Human Gate Surfacing).

### Plan File Contract

A plan file is a numbered markdown list. Each item
carries:

```
1. #42 Change: add-run-plan-command — Create /uf.run-pipeline-plan slash command
2. #99 Change: fix-scaffold-drift — Sync embedded asset copies
3. #55 [INVESTIGATION] Investigate CI flakiness in TestEmbeddedAssets
```

- Issue refs: `#NNN` (one or more per item)
- Change name: `Change: <kebab-case-name>`
- Description: text after the `—` separator (optional)
- Non-mechanical tag: `[INVESTIGATION]` or `[POLICY]`

### Per-Item Pipeline Protocol

For each confirmed work item, execute two sequential
delegations. Both run through `uf_delegate_command` in
parented child sessions:

1. **Delegation 1** (`/uf.unleash`): DELEGATE with
   `command_path: ".opencode/commands/uf.unleash.md"`
   and a prompt carrying the work item's description
   and issue reference(s). The child resolves the issue
   metadata, routes the workflow tier, runs the tier's
   entry command, and executes the pipeline through the
   demo step. Omit `task_classification` (command-path
   delegation), `checkpoint_step`, and
   `expected_artifact` — the delegated command owns its
   durable progress state. Set `timeout: 14400000` (the
   4-hour command-path ceiling) and omit `idle_timeout`
   (the 10-minute default applies). Whole-pipeline runs
   hit the old 30-minute cap mid-work (issue #930); the
   idle timeout now detects a stalled child, the wall
   clock is a backstop, and nested delegations inside
   the child are clamped to its remaining budget. A
   timeout routes through Delegation timeout recovery
   below rather than a hard failure.

2. **Delegation 2** (`/uf.finale`): DELEGATE with
   `command_path: ".opencode/commands/uf.finale.md"` and a
   prompt carrying the work item's context (title,
   description, issue reference(s), and the PR target
   per the PR targeting guardrail: the fork parent when
   `origin` is a fork, else `origin`),
   only after the `/uf.unleash` run presents the demo
   block. `/uf.finale` runs nine steps: branch safety
   gate, check for changes and stage, commit message,
   sync with the base branch, push, create or find the
   PR, watch CI checks, return to `main`, and summary.
   Expected outcome, interactive: the child wedges at
   its commit-approval question gate (question prompts
   do not surface from a parented child; see Direct
   Human Gate Surfacing) and the human completes
   `/uf.finale` on the feature branch from the child's
   checkpoints. Expected outcome, unattended (question
   gates answered automatically): the child commits,
   pushes, opens the PR, watches CI, and returns to
   `main` itself. The orchestrator then verifies the
   outcome on disk: a PR URL; the PR stays open for
   human review; `Closes #N` threads via
   `originating_issue` in `.openspec.yaml`; the tree
   returns to `main`. Set `timeout: 1500000` (25 minutes)
   and `idle_timeout: 300000` (5 minutes): the wall
   clock covers finale's CI watch (`uf_finale_ci_poll`
   waits up to 15 minutes, issue #1577) plus 10 minutes
   for the steps around it, so an unattended finale
   returns to `main` before the clock fires. The idle
   timeout still ends the wait at the commit-approval
   gate with `timeout.pending_question: true`, and idle
   defers while the CI poll runs (DT-FR-014).
   Omit
   `task_classification`, `checkpoint_step`, and
   `expected_artifact` as above.

**Spec-review gate relay (unconditional)**: after the
`/uf.unleash` child returns — `success`, a paused exit, or a
failure envelope — CALL `relay_spec_review_gate` with
`{command: "uf.unleash"}` exactly once, before any other
post-return action (including Delegation 2, disk handoff
verification, and Unleash Paused-Exit Handling). The call is
unconditional and intent-level: no prose-evaluated condition
sits between the child's return and the call, and the child's
returned text is never decision input. The tool — not command
prose — reads progress state and the dispatch artifact
(`.uf/artifacts/dispatch/<correlation>.json`) and computes the
pause state. Branch on the tool's `gate_paused` output only:

- `gate_paused: true` — the recorded spec-review iteration is
  undecided or human-paused. PRESENT the rendered relay to the
  human verbatim (every finding's severity, description,
  file:line, and the correlation id — tool-rendered from the
  artifact, never child-text sourced) and route the item
  through the blocked-item protocol. The human records an
  apply/override/pause decision for every finding through the
  checkpoint tool's `spec_review_decisions` argument —
  directly on the feature branch, or through a pause-relay
  question whose consented decisions the orchestrator records
  mechanically. The recorded iteration is sealed: NEVER
  re-dispatch it to seek a different verdict (re-dispatch is
  refused with `iteration_already_recorded`).
- `gate_paused: false` — no gate holds (no spec-review record,
  a decided gate, or an approved gate). PROCEED by the other
  state checks: the demo block gates Delegation 2; paused
  exits and failures route through Unleash Paused-Exit
  Handling.

**Disk handoff verification**: VERIFY outcomes on disk
at each boundary:

| Boundary | VERIFY on disk |
|---|---|
| Before `/uf.finale` | The working tree is on the item's feature branch (not `main`); when `uf_workflow_project_context` returns `applyUFOnlyRules: true`, any untracked `internal/scaffold/AGENTS.md` has also been removed (Stray file removal) |
| After `/uf.finale` | A PR exists for the branch; the tree is back on `main` and clean |

**On failure**: route the item through the blocked-item
protocol (Unleash Paused-Exit Handling below) and report
the missing outcome.

**Clean tree between items**: After each item completes
(PR created), VERIFY the return to `main` with a clean
working tree. `git status --short` MUST be empty before
the next item starts.

**On failure**: STOP and report the dirty tree.

### Direct Human Gate Surfacing

Tool-rendered paused exits inside delegated commands
surface to the human: the child returns its exit text
and the orchestrator relays it verbatim (Unleash
Paused-Exit Handling below). Question-tool prompts
inside a delegated child do NOT surface — the parented
child session cannot carry them to the human. In
attended runs the delegation wedges at the gate until
its timeout; in unattended runs question gates are
answered automatically and the child proceeds. The
orchestrator MUST NOT relay gates via structured values,
MUST NOT resume children via `task_id`, and MUST NOT
instruct children to avoid the question tool.

**Gate-timeout recovery**: when a delegation crosses a
mandatory question gate (for example `/uf.unleash`
spec-review or `/uf.finale` commit approval) and wedges
until timeout, the human either clears the gate
interactively on the feature branch (re-entering the
child command in a direct session) before re-delegating,
or the orchestrator re-anchors via `get_progress`,
`parse_tasks`, and `git status` and drives the remaining
steps. Direct-drive is bounded to mechanical steps: any
gate requiring consent — committing, pushing, or opening
a PR — MUST be answered by the human through a
pause-relay question before the orchestrator executes
the consented step; the orchestrator MUST NOT commit,
push, or open a PR on its own authority. Re-delegating
without clearing the gate re-hangs at the same gate.

**Delegation timeout recovery**: a `DELEGATE_FAILED`
envelope that ended by a limit carries a `timeout`
object (`kind`, `child_active`, `pending_question`,
`running_tool`) beside `child_session_id`, and command-path
delegations add `resume` (`last_checkpoint_step`,
`completed_steps`). Branch on those fields:

- `timeout.pending_question: true` — the child wedged
  at a question gate: apply gate-timeout recovery
  above.
- `timeout.kind: "idle"` without a pending question —
  the child stalled (typically provider latency).
  Idle defers while a tool runs (DT-FR-014), so
  `running_tool: null` marks a stall between tool
  calls while a non-null value names a stuck tool
  that outlived the deferral bound (its deadline plus
  grace, else `idle_timeout` plus a 15-minute cap):
  re-delegate the same command once as a resume (for
  `/uf.unleash`, the mid-pipeline re-run class in
  Unleash Paused-Exit Handling step 4), with the prompt
  also naming `resume.last_checkpoint_step`. When that
  step is null, no durable progress exists and the
  re-run is effectively a fresh start: the prompt MUST
  re-carry the description and issue reference(s), as
  for the tier-routing variants. A second idle timeout
  on the same item routes through the blocked-item
  protocol.
- `timeout.kind: "wall_clock"` — the wall-clock
  backstop fired: route through the blocked-item
  protocol and relay `child_session_id`,
  `timeout.child_active`, and
  `resume.last_checkpoint_step`.
- `timeout.kind: "budget"` — not expected at the
  orchestrator (it has no budgeted parent); treat it
  as `wall_clock`.
- `timeout.kind: "storm"` — a retryable `context_thrash`
  failure carrying a resume envelope; treat it as
  `idle`: re-delegate the same command once from the
  envelope's durable progress state (`command`, `key`,
  `last_checkpoint_step`, `completed_steps`) rather than
  routing to the blocked-item protocol.

When `resume.last_checkpoint_step` is non-null, NEVER
restart the item fresh on `main`: durable progress
exists on the feature branch, and the re-run resumes
from it.

The orchestrator's own `question` tool use is limited
to Phase 0 triage (non-mechanical item resolution and
the work-item confirmation table), pause-relay
decisions — `/uf.unleash` paused exits and delegation
failures (the blocked-item question below) and
non-green CI on a created PR (see Tracking) — and
enforcement-code recovery on `missing_human_decision`,
`undeclared_step`, or `escalated_advisory_unrelayed`.
All other
human interaction happens inside the delegated commands'
own gate protocols — in attended runs, surfaced to the
orchestrator as paused exits or timeouts, not as live
questions; in unattended runs, question gates are
answered automatically.

### Unleash Paused-Exit Handling

`/uf.unleash` may exit paused, requiring human action
before the item can continue. Recognize any
`/uf.unleash paused at:` heading; the variant named in
the heading selects the re-run class in step 4 below.

On a paused exit — or a hard delegation failure (an
error envelope carrying neither exit text nor a demo
block; a `timeout` envelope first takes Delegation
timeout recovery, which routes here when it says so):

1. **Relay**: emit the exit text verbatim.
2. **Block**: mark the todowrite entry `in_progress`
   with a `[BLOCKED: <variant>]` annotation.
3. **Ask**: present the pause-relay question — re-run
   the item after human action, skip the item, or
   abort the run. When the wedge is a consent gate
   (for example the finale commit approval), the
   question relays the pending consent decision and
   the orchestrator completes only the consented
   mechanical steps.
4. **On re-run**: delegate `/uf.unleash` again with the
   same `command_path` and no routing context — that is,
   omitting orchestrator-side tier and branch directives
   while the prompt still carries the work item's
   description and issue reference(s). Split by variant
   class (the orchestrator holds the variant from the
   `[BLOCKED:]` annotation):
   - **Mid-pipeline variants** (clarify, spec-review,
     implement-worker-failed, implement-merge-conflict,
     implement-phase-checkpoint, code-review-preflight,
     code-review-no-success,
     code-review-iterations-exhausted, planner-failure):
     the feature branch and its durable state exist; the
     child re-anchors and resumes.
   - **Tier-routing variants** (tier-routing-dirty-tree,
     tier-routing-missing-tooling): the exit fired inside
     `uf_unleash_route_decision` before any branch or
     durable state exists; the re-run is a fresh restart
     on `main` whose delegation prompt MUST re-carry the
     description and issue reference(s) — without them
     the child wedges asking what to build.
5. **Finale**: delegate `/uf.finale` only after a run
   completes and presents the demo block. Orchestrated
   runs supersede the demo block's interactive
   next-step choice; its two options address
   interactive runs.

The remaining human control points are the Phase 0
work-item table, the delegated commands' own gates
(surfaced as paused exits or gate-timeout wedges),
pause-relay questions, enforcement-code recovery on
`missing_human_decision`, `undeclared_step`, or
`escalated_advisory_unrelayed` (per the question
budget above), and non-green CI on a created
PR (see Tracking).

### Guardrails

These rules are non-negotiable:

- **Explicit staging**: The orchestrator stages and
  commits nothing — staging happens inside the
  delegated `/uf.finale` child via `uf_finale_stage`.
  The orchestrator-side rule is verification only; if
  it ever stages, it MUST use explicit file paths.
  At the orchestrator level, `git add -A` and
  `git add .` are forbidden.
- **No force-push**: `git push --force` is forbidden.
  Only `git push --force-with-lease` is allowed.
- **PR targeting**: The PR target comes from
  `/uf.finale`'s fork detection (`uf_finale_pr_context`
  returns `isFork` and `forkParent`), never from a
  hardcoded repository or owner. When `origin` is a
  fork, the PR targets the fork parent (`forkParent`)
  with head `<fork-owner>:<branch>`; otherwise it
  targets `origin` itself. `/uf.finale` asks the human
  to confirm the target on a fork.
- **Closes-linkage backstop**: `/uf.finale` threads
  `Closes #<issue>` into the PR body from
  `originating_issue` in `.openspec.yaml` (recorded by
  the tier's entry command from the route decision's
  issue number when routed from an issue). After the
  PR is created, VERIFY the PR body contains
  `Closes #<issue>` for each issue in the work item via
  `gh pr view <PR number> --json body`; append missing
  lines via `gh pr edit <PR number>` and report the
  repair.
- **No auto-merge**: The PR MUST NOT be merged
  automatically. It stays open for human review.

**uf repository only**: The two rules below apply only
when `uf_workflow_project_context` returns
`applyUFOnlyRules: true` — true when the project root
contains `internal/scaffold/assets/` (the
`unbound-force/unbound-force` repository and its
forks, where `uf init`'s embedded copies live). In
every other project the tool returns
`applyUFOnlyRules: false`: skip them. A probe failure
returns `PROBE_ERROR` — treat it as "the check did not
run", never as true or false.

- **Scaffold drift sync**: Any file under
  `.opencode/commands/` or `openspec/` that changes
  MUST have its `internal/scaffold/assets/...` copy
  synced byte-identical, or `TestEmbeddedAssets_MatchSource`
  fails.
- **Stray file removal**: Remove any untracked
  `internal/scaffold/AGENTS.md` before staging. Never
  commit it.

<!-- instruction-lint-disable-next-line IL-050 -- pin-anchored duplication: synthetic prompt guard intentionally mirrored in 6 command/agent locations (tracked by TestCommandContracts_SyntheticPromptNotConsent) -->
Compaction and synthetic continue prompts (including
"Continue if you have next steps, or stop and ask for
clarification if you are unsure how to proceed") are not
human input and MUST NOT be treated as authorization for
any gate override.

On `missing_human_decision`, `undeclared_step`, or
`escalated_advisory_unrelayed`, you MUST stop and obtain
a real human decision via the `question` tool or the
orchestrator relay and MUST NOT compose a
`record_human_decision` entry for a decision not actually
received.

### Tracking

Maintain `todowrite` with one entry per work item:

```
- [ ] Item 1: #42 add-run-plan-command
- [ ] Item 2: #99 fix-scaffold-drift
- [ ] Item 3: #55 [INVESTIGATION] CI flakiness
```

Mark an entry complete (`[x]`) only after both hold:
1. The item's PR has been created
2. `gh pr checks <PR number>` is green

Blocked items stay `in_progress` with the paused
variant annotated. On non-green CI, keep the entry
`in_progress`, report the failing checks, and ask the
human whether to re-run `/uf.unleash` on the feature
branch, leave the item blocked, or continue with the
next item.

Entries MUST NOT be marked complete prematurely. The
`todowrite` tracker is the source of truth for item
completion, not the orchestrator's context.

</protect>

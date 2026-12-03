---
description: Weekly unattended distill — deterministic scope, theme grouping, and rolling per-theme PRs via MCP server.
agent: distiller
---

# Command: /dewey-distill-auto

## Description

Unattended weekly pipeline for draft curation. Computes deterministic scope from
git (`learnings - cited - policy exclusions`), groups uncited learnings into
themes (must-colocate supersessions, embedding/tag assignment with provenance),
and manages rolling per-theme PRs (`dewey-distill/<sanitized>` branch, draft
`tier: draft` only, review-queue body). No `HUMAN_GATE` questions; no validated
writes. Run it from any scheduler or agent runner, on any cadence, in a clean
checkout; it needs no trigger issue or argument.

Uses MCP tools exclusively, with two documented exceptions: the mandatory startup
gates run `dewey gate auto-answer` and `dewey gate distill-unattended`, which
never touch the store. While the server runs it holds an exclusive lock on
`.uf/dewey/dewey.lock`.

## Usage

```
/dewey-distill-auto
/dewey-distill-auto --dry-run
/dewey-distill-auto --backlog-from 2026-10-25 --dry-run
/dewey-distill-auto --backlog-from 2026-10-25
```

Flags (parsed from the invocation text before any pipeline stage):

- `--dry-run` — output-only preview: run scope and grouping normally,
  then pass `dry_run: true` to the `rolling_pr` tool and stop after its
  preview result. No branch is created, no article is written, no PR is
  opened or edited, and no run artifact is recorded — the preview result
  is the run's entire output. The preview still enforces the
  clean-tracked-tree precondition (the real run would fail on a dirty
  tree), so a passing preview means an executable run.
- `--backlog-from YYYY-MM-DD` — one-time backlog bootstrap (FR-020):
  pass `backlog_from: "YYYY-MM-DD"` to the `scope` tool so only learning
  identities created on or before that date (the accumulated backlog
  partition; legacy identities without a timestamp always pass) enter
  scope. The weekly steady state handles everything created after the
  date.

Any other argument is ignored — a caller that still appends a trigger
reference such as `#N` gets exactly the run `/dewey-distill-auto` would
perform.

Prerequisite: the user's global opencode-supervisor config file (the
supervisor's own config under the user's XDG or home config root, never this
repository) must carry a profile matching this command
(`"match": {"command": "dewey-distill-auto"}`); `dewey gate distill-unattended`
refuses until it does. That file is engineer-authored supervisor state: refer
to it in words only, never by its path, in any tool argument. The supervisor
blocks every tool call that names it, and no approval unblocks that.

<protect>
## Instructions

### 0. Startup Gates (MANDATORY)

Before any pipeline stage, run `dewey gate auto-answer`. Treat non-pass as
refusal: stop before scope and relay output. Do not retry.

Then run `dewey gate distill-unattended`. On refusal (exit 1 — the global
opencode-supervisor profile for this command is absent or unverifiable; the
verdict's Fix says how to add it), the no-op run artifact is already recorded
under `.uf/dewey/distill-runs/`: stop before scope and relay the verdict. Do not
retry, and post nothing anywhere.

### 1. Scope Computation (Deterministic, No Question)

Call the `scope` MCP tool (no arguments unless `--backlog-from` was
supplied — then pass `backlog_from` with the date; the vault, the
default-branch ref
via the `gitref` precedence chain: vault config → global config →
`DEWEY_DEFAULT_BRANCH_REF` → git config `dewey.defaultBranchRef` →
`origin/main`, and the exclusion policy all resolve server-side). Tool behavior
per `contracts/scope.md`:

```
learnings = ls_tree(ref, .uf/dewey/learnings/) -> {identities}
compiled_blobs = ls_tree(ref, .uf/dewey/compiled/) -> {paths}
cited = union(parse_frontmatter(blob).sources for blob in compiled_blobs)
raw = learnings - cited
filtered = raw - policy.exclude_tags.matches(raw)
return {all, cited, in_scope: filtered, provenance: git:<ref>:<sha>}
```

Policy `.uf/dewey/distill-policy.yaml` optional, bounded (≤16 KiB, depth ≤3,
≤100 entries, 200 chars each); `["*"]` overly-broad exclusion ignored with
warning; malformed entries warned/skipped, run proceeds. Fallback when not git
or no ref: scan `.uf/dewey/learnings/*.md` + SQLite `pages` namespace `learning`,
provenance `filesystem:degraded` + warning, no panic. Never call `question`;
assert via log grep `question` == 0. If `in_scope == ∅` write durable no-op
artifact `.uf/dewey/distill-runs/<YYYYMMDD-HHMMSS>.json` `{schema: 2, run_at, scope_size:0, themes:[], prs_touched:[], no_op_reason:"empty scope"}` and exit — no PR, no
comment.

Otherwise the result carries a `run_id`: the server recorded the scope
as a run. Keep only that `run_id` — never copy `in_scope`, themes,
members, or decisions into a later call. Every later stage reads them from
the run server-side.

### 2. Grouping Into Themes

Call `group_learners` MCP tool with `run_id` set to the scope result's
`run_id` and nothing else, per `contracts/grouping.md`. The tool reads the
scope from the run, records the themes back to it, and returns a summary
(theme names, member counts, decision mix) — the full themes stay in the
run. If it reports the run is stale (vault HEAD or scope changed since
scope ran), call `scope` again and continue with the new `run_id`. Grouping:

1. Build must-colocate components from `supersedes` frontmatter edges (FR-009).
2. For each component compute closest compiled article via embedding cosine (Ollama/Vertex/OpenAI-compatible via `embed.NewEmbedderFromConfig`) or tag centroid.
3. If distance < threshold or tag match assign to that theme; else new-theme bucket.
4. Tie within margin → deterministic centroid tie-breaker, log ambiguity (FR-010).
5. LLM judge (Jev) behind flag only if configured; server-side, every decision logged.

Every `AssignmentDecision` persisted with `{source: embedding_distance|tag_fallback|supersession_coercion|tie_breaker|llm_judge, confidence 0..1, details}`. Embeddings
unavailable → tag fallback, log degraded mode. Results: one theme per
rolling PR, recorded in the run.

Sanitization gate: learnings scanned by `sanitize` per-source; critical/high
findings (prompt injection, data URIs, exfiltration) dropped from synthesis
prompt; PR body notes `sanitization: dropped <id> (critical)`.

### 3. Rolling Per-Theme PRs with Review Queue Body

Call `rolling_pr` MCP tool once, with `run_id` set to the same `run_id`
(plus optional per-theme `lint` findings), per `contracts/rolling-pr.md`. Never
pass `themes`: the tool reads them from the run. Pass `dry_run: true` when
invoked with `--dry-run`, then stop after the preview result — report the
would-be per-theme actions and exit; no run artifact is recorded on a dry
run. If the call fails or times out part-way, the run artifact already
records the themes it finished (`status: incomplete`, `themes_completed`);
report those and stop rather than retrying:

Per theme `branch = dewey-distill/<sanitized>` where sanitize:
lowercase → replace `[^a-z0-9]` with `-` → collapse `--` → trim `-` → `untagged` if empty → truncate base to 50 chars → append `-`+8-hex `sha256(theme)[:8]` → collision append `-2`/`-3` lexicographically. Max total `dewey-distill/<sanitized>` 80 chars; traversal `..`/`/` rejected; charset `[a-z0-9-_/]+`.

The tool implements the contract's behavior server-side — the agent never runs these git or gh commands itself (they are not on its bash allowlist):

- If open PR exists via `gh pr list --label dewey-distill --state open` → `git fetch origin/<branch>`, rebase preserving human commits (fixup! or non-distiller author), compare working-tree vs `origin/<branch>` last-committed content; if human edited file also regenerated refuse overwrite, label `needs-human-resolution`, list files in body, skip that file; else regenerate draft articles + hygiene, `gh pr edit` body, `git push --force-with-lease`.
- Else → create branch, write draft articles (`tier: draft` + `validity`/`superseded_by` hygiene), `gh pr create --label dewey-distill --body ReviewQueue`, plus `human-gate` unless `distill.merge: auto`.
- Citation audit (`distill.audit_sample` per theme, default 4): a blind judge rates a sample of the run's new cited sentences SUPPORTED, PARTIAL, or UNSUPPORTED; the body lists the result, and an UNSUPPORTED verdict or a failed audit labels the PR `hold` (lifted by a later passing audit). In `distill.merge: auto`, tooling merges a PR without `hold`; merged articles stay `tier: draft`.
- Conflicts on rebase → leave markers, label `needs-human-resolution`, body lists files.
- Closed PR for same theme → fresh create, never reopen.
- No new learnings for theme → leave open PR untouched, no empty push.
- Concurrency: `gh pr list → branch exists` check before create; push uses `--force-with-lease=<branch>:<expected-sha>` CAS; on stale info retry as update once.
- Never write `tier: validated`; server guard rejects.

Review queue body per article (capped 65k, escaped Markdown for `[ ] ( ) ! # * _ ` < >`):

```md
## <article title> (`<path>`)
**What changed**: <1-line theme delta>
**Newly cited**: `learning/<id>` (N)
**Supersessions**: `<successor> supersedes <target>`
**Lint**: `anchor_drift` / `embedding_gap` findings
**Confidence**: avg + per-decision distances
```

The tool also writes durable artifact `.uf/dewey/distill-runs/<ts>.json` `{schema: 3, run_at, run_id, status, scope_size, themes, themes_completed, prs_touched, no_op_reason?, error?, merge?, audits?}` — before the first theme, then after each — and logs provenance. The `schema` field is the record's JSON schema version (3 today) so future field changes remain distinguishable across the append-only history.

### 4. Report

Log themes, PRs touched (branch, PR number, head SHA, human commits preserved),
sanitizations dropped, lint findings, citation audit results (held PRs first), and no-op reasons. No promotion; human vouch
via merge of `human-gate` PR enables #203 trust derivation (`dewey doctor` shows
`validated` after re-index via blob equality).

## Constraints

- Never call `question` tool; fallback to deterministic scope.
- Never write `tier: validated`; only `tier: draft`.
- Never run raw git or gh write commands — they are not on the distiller's
  bash allowlist; the `rolling_pr` tool performs every git and gh mutation
  server-side, confined to `dewey-distill/*` branches.
- Never call `promote` or validate without human merge.
- Keep API keys out of logs.
</protect>
<!-- dewey:scaffold dev sha256:6e23bb7721b0e9d716906ae06084923636190f41b8b8d44292cd37844acd4fe1 -->

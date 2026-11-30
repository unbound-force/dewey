# Contract: Rolling PR

## Input

- `run_id`: the scope tool's `run_id`, after `group_learners` recorded its themes. The themes are read from the run file; a stale run is refused before any work (see the scope contract's Stale-run refusal), and a run with no recorded grouping is refused with a pointer to `group_learners`.
- `themes: Theme[]` (**deprecated**, kept for one release): the pre-`run_id` input. Passing it together with `run_id` is an error.
- `dry_run` (optional, bool): output-only preview (the `--dry-run` flag) — see Dry Run below
- Existing open PRs (via `gh pr list --label dewey-distill --state open`)

## Preconditions

- **Clean tracked tree**: the run takes over the working tree (branch checkout, article writes, rebase, push), so the vault's tracked files MUST be clean before the run starts; uncommitted tracked changes refuse with `vault has uncommitted tracked changes; commit or stash before distilling`. This precondition is enforced identically on real runs and dry runs — a passing preview means an executable run. Untracked files are tolerated (they are never touched).
- **Working-tree takeover**: during the run the vault's checked-out branch moves (`dewey-distill/<theme>` per theme, back to the starting branch at the end). Concurrent editors will observe branch switches; humans should not edit the vault while a distill run is in progress.

## Behavior

Per theme:

1. Branch `dewey-distill/<sanitized>`.
2. If open PR exists for branch → `git fetch origin/<branch>`, rebase preserving human commits, regenerate draft articles + hygiene, `gh pr edit` body, `git push --force-with-lease`.
3. Else → create branch, write draft articles (`tier: draft` + `validity`/`superseded_by` hygiene), `gh pr create --label human-gate --body ReviewQueue`.
4. Conflicts on rebase → leave conflict markers, label `needs-human-resolution`, body lists files.
5. Closed PR for same theme → fresh create, never reopen.
6. No new learnings → leave open PR untouched, no empty push.
7. Never write `tier: validated`; server guard rejects.

## Dry Run

`dry_run: true` (the `/dewey-distill-auto --dry-run` preview, FR-020 backlog planning): the run enforces the same clean-tree precondition and resolves the same open-PR mapping a real run would, then performs **no mutation** — no branch checkout, no article write, no push, no `gh pr create`/`gh pr edit`. Each theme returns one would-be result: `would_create` (no open PR for its branch) or `would_update` (open PR found, PR number carried). A dry run records **no durable run artifact** — the preview result is the run's entire output, and the append-only `.uf/dewey/distill-runs/` history describes only real runs.

## Run Artifact (schema 2)

Every real run writes one `.uf/dewey/distill-runs/<YYYYMMDD-HHMMSS>.json` record (field list in the scope contract's Durable No-Op Record), kept current as the run progresses so an interrupted run still leaves an audit trail:

- **Written before the first theme** with `status: running`, `run_id` (empty for the deprecated `themes` input), and the full `themes` list.
- **Rewritten atomically after each theme**, adding it to `themes_completed` and its branch to `prs_touched`.
- **Closed** as `status: complete`, or as `status: incomplete` with `error` set. A cancelled call (for example an MCP timeout) records the themes it finished; the run checks for cancellation between themes. A process killed outright leaves `status: running` with the same lists.
- **Refused runs are recorded**: a run refused before its first theme (dirty tracked tree, failed `gh pr list`, invalid branch) leaves an `incomplete` record with no completed themes and the refusal as `error`.
- A failed per-theme rewrite does not stop the run; the closing write repairs it, or reports the failure.

After a partial run, the caller reports what was completed and does not retry within the same run.

## Branch Sanitization (FR-011)

Theme names derive from attacker-influenced tags/embeddings (394 near-duplicate tags) and optional LLM judge. Branch mapping `dewey-distill/<sanitized>` MUST define charset, length, and collision handling:

- Lowercase.
- Replace any rune not in `[a-z0-9]` with `-`.
- Collapse consecutive `-` to single `-`; trim leading/trailing `-`.
- If empty after sanitization → `untagged`.
- Truncate base to 50 chars (trim trailing `-` after truncation).
- Append `-` + 8-hex short-hash `sha256(theme)[:8]`.
- Example: `Auth/SSO..Flow` → `auth-sso-flow-a1b2c3d4`; `/` → `untagged-<hash>`; `../../etc/passwd` → `etc-passwd-<hash>`; 250-char tag → `a…(50)-<hash>`; control chars / Unicode → `-` collapsed.
- Collision: hash suffix makes collisions negligible; if two themes still collide on `dewey-distill/<sanitized>` (hash collision), append `-2`, `-3` by lexicographic theme order.
- Validation: `[a-z0-9-]{1,59}` after prefix; max total `dewey-distill/<sanitized>` 80 chars; traversal rejected if `..` or `/` in sanitized.

Tests: `/`, `..`, `//`, control chars, 250-char, Unicode, duplicate theme names → distinct branches; `[a-z0-9-]` only.

## Sanitization Gate

Learnings are scanned by `sanitize` per-source; grouping→compile→PR-body MUST consume findings:

- Critical/high findings on a learning (prompt injection, data URIs, exfiltration links): drop from synthesis prompt; note `sanitization: dropped <id> (critical)` in PR body.
- PR body fields (`What changed`, `Newly cited`, `Supersessions`) interpolate only escaped Markdown: escape `[`, `]`, `(`, `)`, `!`, `#`, `*`, `_`, `` ` ``, `<`, `>`; truncate identity lists at 100, link to full scope file.
- Synthesis prompt omits HTML comments, `<!--` blocks, and `data:` URIs from learning content.

## Human-Commit Preservation & Regeneration Guard (FR-015)

- Preservation is not only rebase semantics: before regenerating draft articles, compare working-tree file content to `origin/<branch>` last-committed content for that path.
- If human edited a file the run also regenerates (content differs from run's last committed output for that path), refuse to overwrite: label `needs-human-resolution`, list files in body, skip that file; human work stays in history and is surfaced, not silently replaced.
- Rebase preserves fixup commits by message (`fixup!` or non-distiller author) — verified by commit-message preservation.

## Concurrency for PR Creation

`concurrency.group` serializes workflow runs only. Two distiller runs racing on `gh pr list → gh pr create` for same theme MUST:

- Search for existing branch/PR immediately before create; if conflict (branch exists), treat as update path.
- Push uses `git push --force-with-lease=<branch>:<expected-sha>` CAS; on `stale info` retry as update once.

## Review Queue Body (per article)

```md
## <article title> (`<path>`)
**What changed**: <1-line theme delta>
**Newly cited**: `learning/<id>` (N)
**Supersessions**: `<successor> supersedes <target>`
**Lint**: `anchor_drift` / `embedding_gap` findings
**Confidence**: avg + per-decision distances
```

Escaped per Sanitization Gate; capped at 65k chars total body.

## Tests

- Two themes → two PRs, draft only.
- Second run updates same PR, preserves fixup commit.
- Empty update → SHA stable.
- Closed → new PR.
- Conflict → label + body notes.
- Attempted validated write → rejected.
- Poison tag `../../x` → sanitized branch, no traversal.
- Human edit + regeneration → not overwritten, flagged.
- Racing create → single PR, second becomes update.
- Dry run → `would_create`/`would_update` per theme, no gh call past list, no branch, no artifact; dirty tree still refuses. Holds for `run_id` input too.
- Run artifact carries `schema: 2`.
- `run_id` round trip (scope → group_learners → rolling_pr) → `complete` artifact carrying the `run_id`.
- Cancelled during the second theme → `incomplete`, `themes_completed` holds the first, no temp files left.
- Dirty tree refusal → `incomplete` artifact with the refusal as `error`.
- `run_id` with `themes` → error; `run_id` before `group_learners` → error.

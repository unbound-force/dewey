# Contract: Scope Computation

## Input

- `default_ref`: remote default branch (resolved via `gitref` precedence chain)
- `compiled_prefix`: `.uf/dewey/compiled/` (configurable via distill-policy if needed)
- `learnings_prefix`: `.uf/dewey/learnings/`
- `backlog_from` (optional, `YYYY-MM-DD`): bound the scope to learnings created on or before this UTC date — the `--backlog-from` backlog bootstrap (FR-020). Identities embed `{tag}-{YYYYMMDDTHHMMSS}-{author}` timestamps; a learning passes when its timestamp is strictly before the end of the cutoff day. Legacy identities without an embedded timestamp always pass. An unparseable date fails closed with an error — never a silently unbounded or silently empty scope.

## Behavior

```text
scope(ref):
  learnings = ls_tree(ref, learnings_prefix) -> { identities }
  compiled_blobs = ls_tree(ref, compiled_prefix) -> { paths }
  cited = union( parse_frontmatter(blob).sources for blob in compiled_blobs )
  raw = learnings - cited
  filtered = raw - policy.exclude_tags.matches(raw)
  run_id = record_run(filtered)   # only when filtered is non-empty
  return { all: learnings, cited, in_scope: filtered, provenance: git:<ref>:<sha>, run_id }
```

Fallback when not git / no ref: scan `.uf/dewey/learnings/*.md` + SQLite `pages` with `namespace=learning`; provenance `filesystem:degraded` + warning.

## Run State (`run_id` hand-off)

The later stages (`group_learners`, `rolling_pr`) never take the in-scope set from the agent. A non-empty scope is recorded server-side, and the agent carries only the returned `run_id` (unbound-force/dewey#295: copying ~2,000 identities between calls dropped a learning, cut decisions and truncated JSON).

- **`run_id`**: `YYYYMMDDTHHMMSS-xxxxxxxx` (the scope call's UTC timestamp plus 8 random hex digits). Inputs are validated against this grammar before any path is built, so a `run_id` cannot name a file outside the state directory.
- **Run file**: `.uf/dewey/distill-state/<run_id>.json` `{ schema, run_id, created_at, vault_head, backlog_from, provenance, scope_digest, in_scope[], grouping }`. `grouping` is absent until `group_learners` records its themes.
- **Self-ignoring directory**: `distill-state/` writes its own `.gitignore` (`*`), so run files never appear as untracked changes and are never committed. A symlinked `distill-state` directory is refused on save and on load.
- **Empty scope records no run**: the no-op path returns no `run_id`.
- **Housekeeping**: recording a run prunes state files and leftover `.distill-*.tmp` files older than seven days (best effort; a failed prune never fails the scope call). Run files and artifact rewrites are written atomically through a `.distill-*.tmp` temp file.

### Stale-run refusal

Before doing any work, `group_learners` and `rolling_pr` load the run and refuse it as stale when either check fails:

1. **Vault HEAD moved**: the vault's current HEAD differs from `vault_head`.
2. **Scope changed**: the scope recomputed with the run's `backlog_from` has a different `scope_digest` (sha256 over the sorted in-scope identities). This catches changes that do not move HEAD: a fetched default-branch ref, a policy edit, or new store learnings. In degraded filesystem mode the error adds a hint that background indexing may still be restoring store learnings.

The error says what changed and tells the caller to call `scope` again and use its new `run_id`. A run file with an unknown schema is refused the same way.

## Policy Exclusions (`.uf/dewey/distill-policy.yaml`)

Optional file; when present it is bounded before use (FR-007):

- **Base path**: repository root (vault root if different, resolved via `git rev-parse --show-toplevel` or `config/vault` path; CWD never used). Non-existent → no exclusions.
- **Bounds**: file ≤ 16 KiB, depth ≤ 3, arrays ≤ 100 entries, entries ≤ 200 chars. Over-limit → warn `distill-policy: over limit, ignored` and apply no exclusions; run proceeds.
- **Schema**:

| Key | Type | Valid values | On invalid |
|-----|------|--------------|------------|
| `exclude_tags` | `[]string` | glob per `path.Match` subset `*` `?` `[seq]` on tag namespace; no recursive `**` | warn + skip entry |
| `exclude_stores` | `[]string` | knowledge store names `[a-z0-9-]{1,50}` existing in `knowledge-stores.yaml` | warn + skip entry |
| unknown key | - | - | warn + ignore key |

- **Deny overly broad**: `exclude_tags: ["*"]` or `exclude_tags: ["*/*"]` that would starve scope to empty is rejected with warn `overly broad exclusion ignored`; require at least one non-wildcard char.
- **Precedence**: repo-local `distill-policy.yaml` only; no global policy exists; malformed entry → warn + skip that entry, do not fail run.
- Writes to this file are not produced by distiller; humans own it.

## Durable No-Op Record

Empty scope exits no-op with no PR and no comment, but MUST still record a durable run artifact (FR-021):

- Path `.uf/dewey/distill-runs/<YYYYMMDD-HHMMSS>.json` (also logged to pane) `{ schema, run_at, run_id, status, scope_size, themes, themes_completed[], prs_touched[], no_op_reason, error }`. `schema` is the record's JSON schema version (`2` today; schema 2 added `run_id`, `status`, `themes_completed` and `error`) so future field changes remain distinguishable across the append-only history. `run_id` and `status` are empty on no-op records; `rolling_pr` sets them on its runs (see the rolling-PR contract's Run Artifact section).
- If `in_scope == ∅`, artifact says `no_op_reason: "empty scope"` and is the sole audit surface (PR/issue bodies do not exist on that path).

## Invariants

- FR-005: deterministic from git alone.
- FR-006: never calls `question` tool. Asserted by log grep `question` == 0 in distiller run.
- Empty scope → exit no-op, no PR, no comment, but durable artifact written.
- Provenance logging per grouping decision (FR-010) persisted to durable artifact.

## Tests

- Fixture: 10 learnings, 2 cited → 8 in-scope exact equality.
- Policy excludes `scratch-*` → removed.
- Missing policy → default, no error.
- Empty → no-op with artifact, no `run_id`, no run file.
- Non-empty → `run_id` returned; run file holds the in-scope set; `git status` stays clean with the state directory present.
- HEAD moved, or policy changed with HEAD unchanged → later stage refuses the run as stale.
- Path-traversal or unknown `run_id` → error, no file read outside `distill-state/`.
- Symlinked `distill-state/` → refused.
- State files older than seven days → pruned when the next run is recorded.
- `backlog_from` on/after every fixture timestamp → full set; before every timestamp → empty no-op; invalid date → error result.
- Non-git → degraded, no panic.
- Over-broad `["*"]` → warn, not starved.
- 5 MB / 500-entry policy → bounded, warn.

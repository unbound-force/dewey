## Why

The distill grouping threshold became configurable (`distill.similarity_threshold`, #298) because the default 0.5 lets almost every learning fall onto an existing article by tie-breaker. Raising it makes articles sharper, but every learning that clears no article then falls back to tag grouping as a new theme, and every theme opens a rolling PR.

Measured on the unbound-force vault (2,158 in-scope learnings, 40 compiled articles) with `embeddinggemma:latest` and tie margin 0.01:

| Threshold | Articles updated | New themes | New theme sizes (1 / 2 / 3–5 / 6+) | PRs |
|---|---|---|---|---|
| 0.5 | 30 | 2 | 2 / 0 / 0 / 0 | 32 |
| 0.62 | 31 | 101 | 63 / 19 / 11 / 8 | 132 |
| 0.65 | 31 | 182 | 118 / 26 / 26 / 12 | 213 |

Most of the PR volume is single- and two-learning themes. Nothing in Dewey holds them back, so a sharper threshold costs a PR per stray learning. In a simulated steady state (the backlog distilled, then two weeks of new learnings) no new themes open at all, so the cost is concentrated in the backlog run.

## What Changes

Add `distill.min_theme_size` to the `distill:` section of `config.yaml`. After grouping, a new theme (no existing compiled article) with fewer members than the minimum is deferred: it opens no PR, and its learnings stay uncited, so the next run's scope includes them again. Themes that add to an existing article are never deferred. The default, 1, defers nothing.

## Capabilities

### New Capabilities

- `distill.min_theme_size` config value, resolved like `similarity_threshold` and `tie_margin` (per-vault, then global, then default; invalid values warn and fall back to the default).
- `tools.DeferSmallThemes` splits grouped themes into kept and deferred.
- `RecordDeferredDistillRun` and `NoOpReasonAllThemesDeferred`: a run whose every theme is deferred records a no-op artifact instead of failing.

### Modified Capabilities

- `group_learners` records the deferred themes on the run (`grouping.deferred`, `grouping.min_theme_size`); its run_id summary adds `deferred_themes`, `deferred_members` and `min_theme_size`; its deprecated in_scope result adds `deferred`.
- `rolling_pr` lists `deferred_themes` on its run artifact and result, counts deferred learnings in the artifact's `scope_size`, and turns an all-deferred run into a no-op (no artifact on a dry run).
- `dewey doctor` shows `min_theme_size` and its source beside the threshold and margin.

### Removed Capabilities

- None

## Impact

- **Files**: `tools/distill_config.go`, `tools/distill_defer.go` (new), `tools/distill_tools.go`, `tools/distill_run.go`, `tools/rolling_pr.go`, `cli.go`, `server.go` (tool descriptions), tests, `README.md`, `AGENTS.md`.
- **Behavior**: unchanged unless `min_theme_size` is set above 1.
- **Agents and commands**: no prompt changes. The distiller already passes only `run_id` between stages; an all-deferred run returns a successful no-op from `rolling_pr`.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

The deferral is recorded on the run file, the tool summaries and the run artifact, so every stage and the human reviewer see what was held back and why.

### II. Composability First

**Assessment**: PASS

No new dependencies. The deferral is a pure function over the grouping output; grouping itself is unchanged.

### III. Observable Quality

**Assessment**: PASS

Deferred themes are named on the run artifact (FR-021 audit surface), and an all-deferred run records a no-op with its own reason instead of disappearing.

### IV. Testability

**Assessment**: PASS

`DeferSmallThemes` and the config resolver are pure and table-tested; the scope → group_learners → rolling_pr round trip is tested for partial and full deferral, real and dry run.

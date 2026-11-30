# Tasks

## 1. Configuration

- [x] 1.1 Add `min_theme_size` to the `distill:` section read by `tools/distill_config.go` (decoded as a number; whole number 1–10000; per-vault, then global, then default 1; invalid values warn and fall back).
- [x] 1.2 Show `min_theme_size` and its source in `dewey doctor`'s distill grouping line (`cli.go`).

## 2. Deferral

- [x] 2.1 Add `tools/distill_defer.go`: `DeferredTheme`, `DeferSmallThemes`, and helpers for deferred names and member counts.
- [x] 2.2 Apply it in the `group_learners` handler; record `deferred` and `min_theme_size` on the run grouping; add deferred counts to the run_id summary and `deferred` to the in_scope result.
- [x] 2.3 In `rolling_pr`, list deferred themes on the run artifact and result, count their learnings in `scope_size`, and record an all-deferred run as a no-op (`RecordDeferredDistillRun`, `NoOpReasonAllThemesDeferred`; nothing on a dry run).

## 3. Tests

- [x] 3.1 Table tests for `DeferSmallThemes` and the `min_theme_size` config resolution, including a fractional value beside a threshold.
- [x] 3.2 Round-trip tests: partial deferral opens PRs for the kept themes only; full deferral is a recorded no-op (real) or records nothing (dry run).
- [x] 3.3 Extend the doctor test to assert `min_theme_size`.

## 4. Docs and verify

- [x] 4.1 Update `README.md`, `AGENTS.md` and the `group_learners` / `rolling_pr` tool descriptions.
- [x] 4.2 Run the CI-equivalent checks from `.github/workflows/`.

# Tasks

## 1. Synthesis

- [x] 1.1 `tools/distill_synthesis.go`: `selectFreshLearnings` (sanitization gate, per-run cap), `composeThemeArticle` (prompt, verification, frontmatter), `buildDistillSynthesisPrompt`.
- [x] 1.2 `rolling_pr`: synthesize in `writeThemeFiles`; scope-based `planThemeWrites`; `skipped` state on a theme synthesis failure; refuse a real run without a synthesizer.
- [x] 1.3 Remove `RenderDraftArticle`, `RenderThemeArticle`, and `newlyCitedMembers`.

## 2. Wiring and config

- [x] 2.1 `NewDistill` takes the server's synthesizer; the `rolling_pr` handler refuses without an available one.
- [x] 2.2 `distill.max_new_per_theme` (default 40) in `tools/distill_config.go`; shown by `dewey doctor`.
- [x] 2.3 PR body: synthesizing model, open conflicts first, held learnings, supersession proposals; total cited counts every source.

## 3. Tests

- [x] 3.1 Compose: new theme, existing article revised, nothing new (no call), cap, sanitization gate, failures, output handling (title, conflicts, proposals, held), cited-source guard.
- [x] 3.2 `ManageRollingPRs`: a synthesis failure skips the theme without a PR or push; refusal without a synthesizer; dry run without one.
- [x] 3.3 Handler refuses without a synthesizer and records no run.
- [x] 3.4 Config resolution for `max_new_per_theme`.
- [x] 3.5 Existing rolling-PR tests run with a deterministic test synthesizer.

## 4. Docs and verify

- [x] 4.1 Amend spec 018 FR-012 and SC-004; add a Recent Changes entry to `AGENTS.md`.
- [x] 4.2 Run the CI-equivalent checks from `.github/workflows/`.

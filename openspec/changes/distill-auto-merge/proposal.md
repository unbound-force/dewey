# Distill auto merge

## Why

Every distill PR carries `human-gate`, so a person must merge it. That gate doesn't catch the falsehoods that remain (#357). The 2026-12-02 run (v3.15.0, 32 PRs) passed the citation-support check everywhere. A blind per-sentence review of all 967 citations then found 0 unsupported, 16 partial and 2 real misstatements. Every token in those misstatements was present in the cited learning; only the meaning was wrong. A person skimming 32 PRs a week won't find them. The gate costs a week of latency and buys no accuracy. A measured machine gate is the first step of the self-correcting distill loop (#357–#361).

## What Changes

- **`distill.merge`**: `human` (the default, today's behavior) or `auto`.
  - In auto mode a new PR carries only `dewey-distill`, and an updated PR has `human-gate` lifted.
  - In human mode an updated PR gets `human-gate` back.
  - Tooling (a downstream auto-merger) approves and merges `dewey-distill` PRs without `human-gate` or `hold` whose changes are all under `.uf/dewey/compiled/`.
- **Citation audit** (`tools/distill_audit.go`). For each theme it writes, the run samples up to `distill.audit_sample` (default 4) of the article's new cited sentences, deterministically by theme. It asks the synthesis model, as a blind judge, to rate each one SUPPORTED, PARTIAL or UNSUPPORTED. The judge sees only the sentence and the learnings its bracket cites; base learnings are read from the vault when the run didn't load them.
  - **Hold:** an UNSUPPORTED verdict, or an audit that couldn't run (judge failure, unparseable reply, no provider), labels the PR `hold`. The body says why and carries a marker. A later passing audit lifts only a hold it placed; a person's `hold` stays.
  - **Needs a person:** in auto mode, a PR that needs a person (rebase conflict, a human edit the regeneration guard protected) is also held.
- **Reporting.** The PR body gains a **Citation audit** line with the counts and every partial and unsupported verdict. The auto-mode preamble says tooling merges the PR and that merged articles stay `tier: draft`. The run artifact (schema 3) records `merge` and `audits` per theme: the loop's health metric across runs. `dewey doctor` shows `merge` and `audit_sample`.
- **Guard.** `distill.merge: auto` with `audit_sample: 0` falls back to human with a warning: auto merge needs its gate.

## Capabilities

### Modified Capabilities

- Distill rolling PRs (spec 018 FR-012): PRs may merge without a person, gated by a sampled citation audit.

## Impact

- `tools/distill_audit.go` (new), `tools/distill_config.go`, `tools/rolling_pr.go`, `tools/distill_synthesis.go`, `tools/distill_tools.go`, `tools/scope.go` (`ReviewQueueArticle.Audit`), `cli.go` (doctor), `server.go` (tool description), `slash_commands.go` and `.opencode/commands/dewey-distill-auto.md`.
- **Cost:** one judge call per written theme (about 4 sentences and their learnings).
- **Trust:** merged articles stay `tier: draft`. Under #203 only a person's `tier: validated` claim vouches, so a machine merge does not. Trust from survival is #361.
- **Default unchanged:** a vault without `distill.merge` behaves as before, plus the audit line in each PR body.
- **Rollout:** set `distill.merge: auto` in the vault's `.uf/dewey/config.yaml`, cover the repo in the auto-merger's configuration, and run an auto-merger version that supports this.
- **Content coverage:** the website's distill guidance (unbound-force/website#499) should mention auto merge and the audit line.

---
topic: distill
tier: draft
compiled_at: 2026-12-27T23:29:19Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - distill-20261129T183738-jay-flowers
  - distill-20261130T213604-jay-flowers
  - distill-20261202T151227-jay-flowers
---

# distill

## YAML frontmatter round-tripping

In `dewey tools/rolling_pr.go`, `RenderThemeArticle` uses `setFrontmatterLine` and `renderSourcesBlock` to rewrite frontmatter as text, emitting source identities as unquoted YAML scalars even though `yaml.Unmarshal` honors quotes when decoding into `map[string]any`. [distill-20261129T183738-jay-flowers] An identity containing `: `, which can come from a Git `user.name`, can turn into a YAML mapping when emitted without quotes and silently disappear from `parseArticleSources`, which keeps only string items. [distill-20261129T183738-jay-flowers]

Exercise the guard that refuses to drop a previously cited source: render onto a base with a quoted `sources: ["id: x"]` entry and assert that rendering returns the refusal error. [distill-20261129T183738-jay-flowers] This negative-path test covers a reachable defense-in-depth branch that a successful round-trip test does not exercise. [distill-20261129T183738-jay-flowers]

## Isolating grouping tests from local configuration

A fixture vault created with `t.TempDir()` does not isolate distill tests from user configuration: `ReadDistillGroupingConfig` checks the vault first, then falls back to `~/.config/dewey/config.yaml`. [distill-20261130T213604-jay-flowers] A global `distill.min_theme_size` of 3 can defer small themes and break grouping-count assertions such as `Grouped == 3` in `TestDistillRun_RoundTrip`, even while CI stays green. [distill-20261130T213604-jay-flowers] The preflight on `quick/distill-backlog-from-replay-test` reproduced the same six tools-package distill failures on the base branch. [distill-20261130T213604-jay-flowers]

When a test needs deterministic grouping, write `.uf/dewey/config.yaml` with a pinned `distill:` section into the fixture vault to shadow the global file. [distill-20261130T213604-jay-flowers] When the test is about staleness or refusal, avoid grouping-count assertions if they are not part of the behavior under test, as `TestDistillRun_BacklogFromReplayed` does. [distill-20261130T213604-jay-flowers]

## Testing the synthesize–verify–repair loop

Use a scripted `llm.Synthesizer` double such as `seqSynth` in `tools/distill_support_test.go` to return configured outputs or errors and record every prompt. [distill-20261202T151227-jay-flowers] A small table can cover first-pass verification failure, successful repair, failed repair that repeats the same bad output, initial provider failure with no repair call, and an error from the repair call itself. [distill-20261202T151227-jay-flowers]

Assert on the call sequence as well as the result: check the prompt count and verify that the repair prompt embeds the previous output verbatim, lists the exact verification problems, and instructs the synthesizer to change nothing else. [distill-20261202T151227-jay-flowers] On successful repair, check the caller-visible `Repaired` audit field and confirm that the unsupported fact is absent from the final article. [distill-20261202T151227-jay-flowers] In the first-pass success test, the single-output `testSynth` also serves as an implicit no-repair check: a spurious repair would re-emit the same output and fail the second verification. [distill-20261202T151227-jay-flowers]

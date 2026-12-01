# Synthesize distill rolling-PR articles

## Why

Spec 018 FR-012 says each rolling PR carries "regenerated compiled articles", and #133, #145, #193 and #295 all assumed an LLM synthesis step. The implementation never had one. `RenderDraftArticle` (7fe5976) pasted every learning in as a raw `## <id>` section, so the render stayed deterministic for SC-004. #297 then made it append to existing articles instead of replacing them (`RenderThemeArticle`).

The 2026-12-01 hub run shows the result (unbound-force/dewey#328):
- unbound-force#1305 (`issue-triage`) had 363 raw sections, about 400 KB. Nobody can vouch for that, so the human merge that #203/#205 rely on becomes a rubber stamp.
- unbound-force#1300 (`fail-fast`) kept prose saying a bug was "still live" while an appended learning said it was fixed. The article contradicted itself, and nothing in the PR said so.

## What Changes

- `rolling_pr` synthesizes each theme's article with the configured synthesis provider, the same one `compile` uses.
  - The prompt holds the existing article body and the theme's new learnings, each inside tags marked as data.
  - The model revises the whole body: it carries forward what still holds, rewrites what a learning says no longer holds, puts unresolved contradictions in `## Open Conflicts`, and cites learning identities inline.
- The output is verified before it is written:
  - Every bracketed citation must name a learning the article may cite.
  - At least one new learning must be cited.
  - New learnings the output does not cite are held for a later run rather than listed as sources.
  - Dewey builds the frontmatter, not the model, so the article always cites everything it cited before.
- New `distill.max_new_per_theme` (default 40) caps the new learnings one run synthesizes into a theme. The rest stay uncited, so they stay in scope for the next run.
- SC-004 becomes scope-based: an article changes exactly when its theme has a new, sanitization-clean member that the article does not cite yet. A run with nothing new makes no synthesis call and no commit.
- A theme whose synthesis fails (provider error, empty or unverifiable output) is skipped with a reason (state `skipped`). Nothing is written or pushed, its PR is left as it was, and the run goes on.
- A real `rolling_pr` run with no available synthesizer refuses up front, before recording a run or touching a branch. A dry run still previews without one.
- Synthesized articles get `compiled_at`, `compiled_by: dewey-distill-auto`, and `synthesis_model`.
- The PR body adds:
  - the synthesizing model;
  - the article's open conflicts, first, so the reviewer starts there;
  - the learnings held for a later run;
  - the synthesis's supersession proposals.
  - The "cited total" is now the article's full source count.
- `RenderDraftArticle` and `RenderThemeArticle`, the raw renderers, are removed.

## Capabilities

### Modified Capabilities

- Distill rolling PRs (spec 018 FR-012, SC-004): articles are synthesized, not appended; capped per run; and scope-based for no-op runs.

## Impact

- `tools/distill_synthesis.go` (new), `tools/rolling_pr.go`, `tools/distill_tools.go`, `tools/distill_config.go`, `tools/scope.go` (review-queue fields), `server.go`, and `cli.go` (doctor line).
- **Breaking for unattended runs without synthesis:** a vault with no synthesis provider configured gets an error from `rolling_pr` instead of raw-append PRs. Configure `synthesis:` in `config.yaml`; `dewey doctor` shows the Synthesis Layer.
- `NewDistill` takes a synthesizer.
- `llm/openai_compatible.go`: the OpenAI-compatible synthesizer resends a request once with `max_completion_tokens` when the provider rejects `max_tokens` (GPT-5 and later), and keeps using it. Without it, GPT-family models on OpenAI-compatible gateways cannot synthesize articles. Found while benchmarking synthesis models for the hub.
- **Content coverage:** synthesis changes what a reviewer checks in a rolling PR (citations, Open Conflicts, held learnings, and supersession proposals instead of raw sections). It is a candidate for a website tutorial on reviewing distill PRs and for a blog post on the benchmark that chose the synthesis model. Website docs sync: unbound-force/website issue (see tasks.md).

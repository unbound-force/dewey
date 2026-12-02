# Tasks

## 1. Verification

- [x] 1.1 `tools/distill_support.go`: per-sentence units (`splitSupportUnits`), distinctive tokens (`supportTokens`), `checkCitationSupport`.
- [x] 1.2 `composeThemeArticle`: run the support check after membership verification; one repair turn (`buildDistillRepairPrompt`) for output failures, none for provider failures.
- [x] 1.3 Calibrate on the 31 closed 2026-12-01 articles.

## 2. Prompt and review queue

- [x] 2.1 Prompt: copy unchanged paragraphs word for word, add new facts in new sentences, cite per sentence, state the mechanical check.
- [x] 2.2 `rewriteStats` and the PR body's Rewrite and Repaired lines.

## 3. Tests

- [x] 3.1 Sentence splitting, tokens, support check cases (supported, parts match, timestamp date, base text, old text under a new citation, new fact uncited, unloaded source, bound).
- [x] 3.2 Repair: unsupported citation, unknown identity, failed repair, provider failure, repair call failure.
- [x] 3.3 Rewrite stats, prompt, PR body.

## 4. Docs and verify

- [x] 4.1 AGENTS.md Recent Changes.
- [x] 4.2 Validate with the hub's synthesis model on real themes. `gpt-6.2-sol` on 8 themes of run 20261201T211253-23f987b3:
  - All 8 produced verified articles, including go-patterns, which the real run skipped.
  - One theme (uf-unleash) needed its repair turn.
  - 6 to 17 existing paragraphs per article were kept word for word.
  - A blind review judged 299 of 300 citations supported. The one miss was an extra identity in a bracket whose other identity supports the sentence.

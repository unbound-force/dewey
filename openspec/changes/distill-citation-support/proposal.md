# Distill citation support

## Why

`distill-synthesize-articles` (#332) verifies only that each bracketed identity is a learning of the theme. A review of the 2026-12-01 hub run (31 rolling PRs, 863 citations, `gpt-6.2-sol`) found that no citation pointed at an unrelated learning and no fabricated facts. But 24 paragraphs, across 7 PRs, asserted facts that no learning in their bracket states (#343):
- Most were old article text: the base articles have no inline citations, and the model folded their sentences into paragraphs ending in a new learning's bracket.
- A few borrowed a fact from another learning of the theme.

The model also put one bracket per paragraph and rewrote every article wholesale, e.g. +53 −143 for 5 learnings. Reviewers couldn't see what changed or which sentence a citation covers (#344). All 31 PRs were closed unmerged.

## What Changes

- **Citation support check** (`tools/distill_support.go`). A bracket covers only the sentence it ends. A cited sentence's distinctive tokens must appear in a learning it cites. An uncited sentence's must appear in the existing article: uncited text is carried forward, so a new fact needs a citation. Tokens are:
  - issue and PR numbers;
  - backticked identifiers, matched literally or by their parts;
  - requirement codes;
  - commit SHAs;
  - ISO dates, which also match a cited identity's timestamp;
  - versions;
  - numbers of two or more digits, other than years.
  
  Prose is not checked: paraphrase is fine, a borrowed figure is not.
- **One repair turn.** Output that fails verification (unsupported sentences, an unknown identity, no new learning cited) goes back to the model once, with its own output and the exact problems. It is verified again, and the theme is skipped if it still fails. Provider failures are never repaired. The PR body lists the problems a repair fixed.
- **Prompt.** Copy every paragraph no new learning changes word for word. Add new facts in new sentences. Rewrite only the sentence a learning supersedes. Cite per sentence. The prompt states that the check is mechanical.
- **PR body.** A new line, "**Rewrite**: K of B existing paragraphs kept word for word; N new or revised".

## Capabilities

### Modified Capabilities

- Distill rolling PRs (spec 018 FR-012): synthesized articles are verified for citation support, not only membership.

## Impact

- `tools/distill_support.go` (new), `tools/distill_synthesis.go`, `tools/rolling_pr.go`, `tools/scope.go` (`ReviewQueueArticle.Rewrite`, `.Repaired`).
- **Cost:** up to one extra synthesis call per theme whose first output fails verification.
- **Stricter for unattended runs:** a theme whose output can't be repaired is skipped rather than opened, and its learnings stay in scope.
- **Calibration:** on the 31 closed articles (3,080 sentences), every uncited-sentence flag was a new fact without its own citation. The cited-sentence flags included the #789 case the review found.
- **Validation:** with `gpt-6.2-sol` on 8 real themes, every theme produced a verified article. One needed its repair turn. A blind review judged 299 of 300 citations supported, against 24 misattributed paragraphs in the run this change fixes.
- **Content coverage:** the website's distill-PR review guidance (unbound-force/website#499) should mention the Rewrite and Repaired lines.

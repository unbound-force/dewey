# Design: synthesize distill rolling-PR articles

## Decisions

### D1: Reuse the compile synthesizer, revise the whole body

`rolling_pr` gets the server's `llm.Synthesizer` (the one `compile` and `curate` use). A dedicated synthesis service would add configuration without adding capability.

The prompt asks for the complete revised body rather than a "changes since" delta. Only a full revision can fix stale prose: the fail-fast article's "still live" claim. The existing body and every learning are wrapped in `<existing-article>`/`<learning>` tags and named as data, and sanitization-dropped learnings never reach the prompt (FR-013).

### D2: Verify, and let Dewey own the frontmatter

The model's output is untrusted.
- **Bracketed citations:** every one must resolve to the base's sources, the base body's own citations, or a fresh learning. Anything else fails the theme.
- **Uncited fresh learnings:** they are held, not listed as sources. They stay in scope, so the next run retries them.
- **Nothing fresh cited:** the theme fails.
- **Frontmatter:** Dewey rebuilds it from the base's sources plus the cited fresh learnings, so a citation the base held can never be lost. The existing "would drop cited source" guard stays as a last check.
- **Model output:** a title the model adds is dropped, and the base's title is kept. A Supersession Proposals section is parsed with `parseSupersessionProposals`, stripped, and listed in the PR body.

### D3: Cap per theme per run

A reviewer can vouch for a bounded revision. `distill.max_new_per_theme` defaults to 40 and resolves like `min_theme_size`: per vault, then global, then default, with invalid values warning.

Held learnings need no bookkeeping. Scope is "learnings no compiled article on the default branch cites", so whatever this run did not cite comes back next run.

### D4: Scope-based SC-004

The old emptiness check compared a deterministic render byte for byte, which an LLM cannot reproduce. The update path's pre-checkout plan now asks `selectFreshLearnings` whether the branch's article leaves any sanitization-clean member uncited. That check is deterministic and makes no synthesis call. With nothing new, the PR is left untouched, exactly as before.

### D5: Fail per theme; refuse without a provider

A provider error or unverifiable output for one theme returns a `themeSynthesisError`. Synthesis runs before any write, so the working tree is clean, and the theme is reported `skipped` with a reason while the run continues.

With no available synthesizer at all, the handler refuses before recording a run. The issue's alternative was a `<theme>.pending.md` sidecar for the interactive curator. It was rejected because on a vault without synthesis it would recreate the problem: one PR of raw learning text per theme.

## Risks

- **Prompt size:** small local models may not fit a large base article plus 40 learnings. Lower `max_new_per_theme`, or use a larger-context provider.
- **Model quality:** the citation checks bound what a weak model can do wrong, but not whether its prose is good. The human merge still decides.

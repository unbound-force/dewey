# Distill rolling-PR synthesis

## MODIFIED Requirements

### Requirement: Synthesized rolling-PR articles (018 FR-012)

Each rolling PR MUST contain compiled articles synthesized from the article the theme joins and the theme's new learnings, at `tier: draft`, plus machine-side learning hygiene edits. The run MUST never write raw learning text as article content, and MUST never write `tier: validated`. Every bracketed citation in a synthesized article MUST resolve to a learning the article may cite. The article's `sources` MUST include every source it cited before the run. A new learning the synthesized article does not cite MUST NOT be added to `sources`.

#### Scenario: Existing article revised

- **GIVEN** a validated article citing one learning and a theme with one new learning
- **WHEN** the run synthesizes the theme
- **THEN** the article keeps its title and prior source, cites the new learning inline, lists both sources, and reads `tier: draft`

#### Scenario: Unverifiable output skips the theme

- **WHEN** the synthesized output cites an identity that is not a learning of the theme, or cites none of the new learnings, or the provider fails
- **THEN** the theme is reported `skipped` with the reason, nothing is written or pushed, and the run continues with the next theme

#### Scenario: No synthesis provider

- **WHEN** a real `rolling_pr` run starts with no available synthesizer
- **THEN** it returns an error naming the missing provider, records no run, and touches no branch; a dry run still previews

### Requirement: Per-run cap

A run MUST synthesize at most `distill.max_new_per_theme` (default 40) new learnings into a theme's article. The rest MUST stay uncited and be listed in the PR body as held for a later run.

#### Scenario: Cap holds the rest

- **GIVEN** `max_new_per_theme: 1` and a theme with three new learnings
- **THEN** one is synthesized, two are held, and the held learnings do not reach the prompt

### Requirement: Scope-based no-op (018 SC-004)

A run MUST leave an open theme PR unchanged (no synthesis call, commit, push, or body edit) when every sanitization-clean member of the theme is already cited by the PR branch's article.

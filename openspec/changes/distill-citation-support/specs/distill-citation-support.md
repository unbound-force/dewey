# Distill citation support

## MODIFIED Requirements

### Requirement: Synthesized rolling-PR articles (018 FR-012)

Every bracketed citation in a synthesized article MUST resolve to a learning the article may cite. A citation MUST cover only the sentence it ends. Each issue or PR number, backticked identifier, requirement code, commit, ISO date, version, and multi-digit number (other than a year) in a cited sentence MUST appear in a learning that sentence cites. Each such token in an uncited sentence MUST appear in the existing article. Output that fails verification MUST get at most one repair turn; a provider failure MUST NOT be repaired.

#### Scenario: Old text under a new citation

- **GIVEN** an existing article stating "#777" and a new learning that does not mention it
- **WHEN** the synthesized article cites the new learning on the sentence stating #777
- **THEN** verification fails for that sentence and the model gets one repair turn naming it

#### Scenario: Repair succeeds

- **WHEN** the repaired output passes verification
- **THEN** the article is written and the PR body lists the problems the repair fixed

#### Scenario: Repair fails

- **WHEN** the repaired output still fails verification
- **THEN** the theme is skipped with the reason, nothing is written, and its learnings stay in scope

#### Scenario: Provider failure

- **WHEN** the synthesis call itself fails
- **THEN** the theme is skipped without a repair call

### Requirement: Rewrite size in the review queue

The PR body MUST report, for a revised article, how many of the existing article's paragraphs were kept word for word and how many paragraphs are new or revised. Rewrapping alone does not count as a revision.

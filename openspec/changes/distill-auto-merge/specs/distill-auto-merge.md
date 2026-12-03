# Distill auto merge

## MODIFIED Requirements

### Requirement: Merge mode (018 FR-012)

`distill.merge` MUST be `human` (the default) or `auto`; any other value MUST fall back to `human` with a warning. In `human` mode every distill PR MUST carry `human-gate`. In `auto` mode a distill PR MUST NOT carry `human-gate`, and an update MUST remove it. `auto` with `distill.audit_sample: 0` MUST fall back to `human` with a warning. Articles MUST stay `tier: draft` in both modes.

#### Scenario: Auto mode opens an ungated PR

- **GIVEN** `distill.merge: auto`
- **WHEN** a run opens a theme's PR and its audit passes
- **THEN** the PR carries `dewey-distill` and neither `human-gate` nor `hold`

#### Scenario: Switching an open PR to auto

- **GIVEN** an open distill PR carrying `human-gate`
- **WHEN** a run in auto mode updates it
- **THEN** `human-gate` is removed

### Requirement: Citation audit

For each theme a run writes, the run MUST judge up to `distill.audit_sample` (default 4) of the article's new cited sentences, chosen deterministically, showing the judge only each sentence and the learnings its bracket cites. An UNSUPPORTED verdict, or an audit that cannot complete, MUST label the PR `hold`. A passing audit MUST remove `hold` only when the PR body carries the audit's hold marker. The PR body MUST report the audit's counts and every non-SUPPORTED verdict, and the run artifact MUST record each theme's audit.

#### Scenario: Unsupported sentence holds the PR

- **WHEN** the judge rates a sampled sentence UNSUPPORTED
- **THEN** the PR carries `hold`, and the body lists the sentence, its citations, the reason and the hold marker

#### Scenario: Judge failure holds the PR

- **WHEN** the judge call fails or its reply is not a verdict for every sampled sentence
- **THEN** the PR carries `hold`, and the body says the audit could not run

#### Scenario: A later passing audit lifts its own hold

- **GIVEN** a PR the audit held
- **WHEN** a later run's audit passes
- **THEN** `hold` is removed

#### Scenario: A person's hold stays

- **GIVEN** a PR carrying `hold` without the audit's marker
- **WHEN** a run's audit passes
- **THEN** `hold` stays

#### Scenario: Needs a person in auto mode

- **GIVEN** auto mode
- **WHEN** an update hits a rebase conflict or a protected human edit
- **THEN** the PR carries `needs-human-resolution` and `hold`

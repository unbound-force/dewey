# Distill minimum theme size

## ADDED Requirements

### Requirement: Minimum new-theme size

`group_learners` MUST defer every new theme (no existing compiled article) whose member count is below the configured `distill.min_theme_size`, and MUST keep every theme that adds to an existing article. Deferred themes MUST NOT open or update a rolling PR, and their learnings MUST remain uncited.

#### Scenario: Small new theme deferred

- **GIVEN** `distill.min_theme_size: 2` and a scope that groups into a two-learning new theme `auth` and a one-learning new theme `db`
- **WHEN** `group_learners` runs by run_id and `rolling_pr` runs on that run
- **THEN** the summary reports `grouped: 2`, `deferred_themes: 1`, `deferred_members: 1`, and only `auth` gets a rolling PR
- **AND** the run artifact lists `deferred_themes: [db]` and `scope_size: 3`

#### Scenario: Existing-article theme never deferred

- **GIVEN** `distill.min_theme_size: 4` and a one-learning theme on an existing compiled article
- **WHEN** the themes are filtered
- **THEN** that theme is kept

#### Scenario: Every theme deferred

- **GIVEN** `distill.min_theme_size: 3` and a scope whose every theme is new and smaller than 3
- **WHEN** `rolling_pr` runs on the run
- **THEN** it opens nothing, returns a successful result with `no_op_reason: every theme deferred below min_theme_size`, and records a no-op artifact naming the deferred themes
- **AND** on a dry run it records no artifact

### Requirement: min_theme_size configuration

`distill.min_theme_size` MUST resolve per field like `similarity_threshold` and `tie_margin`: per-vault `config.yaml`, then global, then the default 1. A value that is not a whole number from 1 to 10000 MUST warn and fall back to the default without discarding the other `distill:` values.

#### Scenario: Fractional value

- **GIVEN** a vault config with `similarity_threshold: 0.62` and `min_theme_size: 2.5`
- **WHEN** the config resolves
- **THEN** `similarity_threshold` is 0.62, `min_theme_size` is 1 from "default", and one warning names the file

## MODIFIED Requirements

### Requirement: Grouping partitions the scope

The themes recorded on a run together with its deferred themes partition the scope (`grouped + deferred_members == scope_size`), instead of the themes alone.

## REMOVED Requirements

None.

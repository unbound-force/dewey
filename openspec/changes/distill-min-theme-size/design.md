## Context

`group_learners` groups the in-scope learnings into themes, one rolling PR each. A theme either adds to an existing compiled article or is new (tag-fallback or embedding grouping with no article above the threshold). Grouping partitions the scope, and the run file carries the themes to `rolling_pr` by run_id (#299).

## Goals / Non-Goals

### Goals

- Let a vault hold back small new themes so a higher similarity threshold doesn't open one PR per stray learning.
- Keep deferred learnings in scope, so nothing is lost and they can join an article or a big-enough theme later.
- Make every deferral visible on the run's audit surfaces.

### Non-Goals

- Changing how grouping assigns learnings (thresholds, tie-breaking, tag fallback).
- Merging small themes into each other or into the nearest article below the threshold.
- Capping the total number of PRs per run.

## Decisions

### D1: Defer after grouping, in the handler

**Decision**: Apply `DeferSmallThemes` to `GroupLearners`' output in the `group_learners` handler, not inside the grouping core.

**Rationale**: Grouping stays a pure partition with its existing contract and tests. Deferral is a policy over its output, applied once, before the themes are recorded on the run, so `rolling_pr` never sees deferred themes.

### D2: Only new themes are deferred

**Decision**: A theme with an `ExistingArticle` is kept whatever its size.

**Rationale**: An update to an existing article is a small, reviewable change, and the article already exists. The PR flood comes from new themes, each of which creates an article.

### D3: Deferred learnings stay uncited

**Decision**: Deferred learnings are not written anywhere; they simply aren't in any theme, so no article cites them and the next run's scope includes them again.

**Rationale**: Scope is "learnings minus citations", so no new state is needed and nothing can be dropped. The cost is that a learning that never finds company is regrouped every run; that is cheap and visible in the deferred counts.

### D4: All-deferred is a no-op, not an error

**Decision**: When the run has a grouping with no themes and at least one deferred theme, `rolling_pr` records a no-op artifact (`NoOpReasonAllThemesDeferred`, naming the deferred themes) and returns a successful empty result. A dry run records nothing.

**Rationale**: "No themes" was an error because it meant the pipeline was driven out of order. With deferral it is a legitimate outcome, and a no-op record keeps it on the audit surface like an empty scope.

### D5: Read the value as a number

**Decision**: `min_theme_size` is decoded as a float and must be a whole number from 1 to 10000.

**Rationale**: Decoding into an int makes a value like `2.5` fail the whole YAML decode, which silently drops `similarity_threshold` and `tie_margin` too. Reading a number and validating it turns that into a warning on this one field. The upper bound keeps the conversion exact.

## Risks / Trade-offs

- A run's PR set no longer covers the whole scope. The summary's `grouped + deferred_members == scope_size` and the artifact's `deferred_themes` make the gap explicit.
- A learning on a niche topic can be deferred for many runs. It stays in scope and visible; lowering `min_theme_size` releases it.

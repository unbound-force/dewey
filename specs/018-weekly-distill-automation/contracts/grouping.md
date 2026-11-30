# Contract: Theme Grouping

## Input

- `run_id`: the scope tool's `run_id`. The in-scope identities are read from the run file, and a stale run is refused before grouping (see the scope contract's Stale-run refusal).
- `in_scope` (**deprecated**, kept for one release): the pre-`run_id` input, the identities themselves. Passing it together with `run_id` is an error. Calling with neither (an empty scope) is an error: `scope` exits no-op before grouping.
- Existing compiled articles (headers + embeddings)
- Explicit supersession links (`supersedes` frontmatter)
- `Embedder` (optional; degraded when unavailable)

## Behavior

1. Build must-colocate components from supersession edges (FR-009).
2. For each component, compute closest compiled article via embedding cosine (or tag centroid).
3. If distance < threshold or tag match, assign to that article's theme; else new-theme bucket.
4. Tie within margin → deterministic centroid tie-breaker, log ambiguity (FR-010).
5. LLM judge (Jev) behind flag: only if configured; server-side, every decision logged.

## Output

- Themes (one per rolling PR), each with its members and every `AssignmentDecision` `{source, confidence, details}`.

With `run_id`, the themes are **recorded to the run file** (`grouping`, overwriting any earlier grouping of the same run) and the tool returns only a compact summary, so no identity or decision passes through the agent:

```text
{ run_id, scope_size, grouped, deferred_themes, deferred_members, min_theme_size,
  embeddings_available, decision_mix: {source: count},
  themes: [{ name, existing_article, members, supersessions, decision_mix }] }
```

With the deprecated `in_scope` input, the tool returns the full `themes: Theme[]` as before and records nothing.

## Invariants

- Supersession-linked pair never split.
- Every decision logged with provenance.
- No judge call when not configured.
- The recorded themes partition the run's scope: every in-scope identity is in exactly one theme (or a deferred theme).
- The `run_id` summary carries no member identities.

## Tests

- 20 learnings / 4 clusters / 3 articles → 1 new theme, 3 assignments correct.
- Supersession pair → same theme.
- Embeddings unavailable → tag fallback.
- Tight margin → tie-breaker path.
- `run_id` → themes recorded to the run, summary returned; grouping twice overwrites the recorded grouping.
- `run_id` with `in_scope` → error; stale run → refused.

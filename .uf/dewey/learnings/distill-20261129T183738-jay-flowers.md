---
tag: distill
author: jay-flowers
category: pattern
created_at: 2026-11-29T18:37:38Z
identity: distill-20261129T183738-jay-flowers
tier: draft
as_of: "dewey@f886d88dbc7f0f1b2c719635e345f1d73cd4c33e"
---

Re-rendering YAML frontmatter by string surgery (dewey tools/rolling_pr.go RenderThemeArticle + setFrontmatterLine/renderSourcesBlock) round-trips values through an unquoted plain-scalar emitter while the parser (yaml.Unmarshal into map[string]any, string items only) is quote-aware. Any identity whose unquoted form is not a YAML string — e.g. a learning identity containing ": " from a git user.name — parses back as a mapping and silently disappears from parseArticleSources output. When a re-render carries a self-verification guard ("refuse if any previously-cited source is missing"), that refusal branch is reachable via exactly such inputs and needs its own negative-path test: render onto a base with a quoted `sources: ["id: x"]` entry and assert the refusal error. Untested defense-in-depth guards rot silently.

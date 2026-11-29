---
tag: frontmatter
author: jay-flowers
category: gotcha
created_at: 2026-11-29T19:17:09Z
identity: frontmatter-20261129T191709-jay-flowers
tier: draft
as_of: "dewey@e26ee333cf58a12764190d725ea8e9b90cd68241"
---

A parse-then-reprint pipeline over YAML frontmatter silently changes types when a scalar contains ": " — a quoted identity like "auth-1: Flowers: Jay" round-trips as a string when parsed, but re-emitting it unquoted into a plain block sequence makes it parse back as a mapping (key "auth-1", value "Flowers: Jay"), so a re-parse-and-compare of sources sees it as dropped. In dewey's RenderThemeArticle this is why append-rendering must verify round-trip safety before writing and refuse with "would drop cited source" instead of writing lossy output. Any rewrite loop over structured frontmatter needs a re-parse gate (parse your own output and compare against the input) — asserting the emitted string alone does not prove the round trip.

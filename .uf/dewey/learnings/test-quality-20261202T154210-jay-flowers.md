---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-02T15:42:10Z
identity: test-quality-20261202T154210-jay-flowers
tier: draft
as_of: "dewey@71170479fe27f36007d42e644fc8f36f160b909a"
---

A renderer test built on a hand-constructed struct stays green when production code stops populating that struct. When a change adds output fields that flow production-computed value → struct assignment → renderer (dewey's ReviewQueueArticle.Rewrite/.Repaired: composeThemeArticle → writeThemeFiles assignment → RenderReviewQueueBody → the gh pr create body file), testing the producer and the renderer separately verifies both endpoints but not the path between them; dropping the wiring assignment regresses the shipped requirement with every test passing. Pin the seam with the existing end-to-end fixture: run the orchestration with the echo synthesizer over an existing-article fixture (which keeps a paragraph verbatim by construction), capture the body file passed to gh pr create, and assert the rendered line appears in the assembled body.

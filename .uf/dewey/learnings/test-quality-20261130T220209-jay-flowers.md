---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-11-30T22:02:09Z
identity: test-quality-20261130T220209-jay-flowers
tier: draft
as_of: "dewey@f4c10e724bbf9350d10690e63a2fc37faf30ccd2"
---

A Go test whose body is only construction and method calls — no assertions — is a panic smoke test, not contract coverage: it stays green through any non-panicking degradation (a leaked goroutine, an advanced send counter, an attempted send). No-op contracts ('nothing is sent, nothing is started') are the most exposed because their failure mode is absence rather than a wrong value, and the no-op path often cannot be driven through a real client (a nil *mcp.CallToolRequest exists only for direct in-package calls). Pin the absence directly in the in-package test: after exercising the no-op path, assert the seam's zero state — session/handler fields nil, goroutine-lifecycle channels (stop/done) nil, send counters zero — and cover each early-return branch of the guard (nil request, nil session, nil params) as separate table-driven cases. A checked-off tasks.md line naming the no-op should trace to a test that can actually fail when the no-op degrades.

---
tag: mcp-testing
author: jay-flowers
category: gotcha
created_at: 2026-11-30T21:55:46Z
identity: mcp-testing-20261130T215546-jay-flowers
tier: draft
as_of: "dewey@f4c10e724bbf9350d10690e63a2fc37faf30ccd2"
---

MCP handler wiring for cross-cutting behavior (progress notifications) is invisible to direct-call handler tests that pass a nil *mcp.CallToolRequest — the reporter no-ops and the suite stays green. Each handler wired to send progress needs one in-memory-client test that sets a progress token and asserts notifications arrived; otherwise a revert of the wiring (unused request parameters compile clean in Go) passes the suite silently. Heartbeat-only reporters add a determinism requirement: with no step() calls, notifications come only from the ticker, so the test must shorten the heartbeat interval (progressHeartbeat test seam) and slow the wrapped workload (e.g., a sleeping fake embedder injected via the Distill.embedder seam) to guarantee at least one notification on a fast fixture — a naive mirror of a per-step test yields zero notifications and is flaky or vacuous.

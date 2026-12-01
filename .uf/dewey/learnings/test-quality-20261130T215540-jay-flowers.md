---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-11-30T21:55:40Z
identity: test-quality-20261130T215540-jay-flowers
tier: draft
as_of: "dewey@f4c10e724bbf9350d10690e63a2fc37faf30ccd2"
---

Distill handler progress wiring must be pinned per-tool: adding newProgressReporter to a handler is only protected by an MCP-level integration test that calls that handler over an in-memory MCP client with a progress token and asserts token echo + strictly increasing progress. The generic heartbeat unit test (slow tool) and a sibling handler's test (rolling_pr) do not cover a second handler (group_learners) even when the spec names both tools explicitly. When a common reporter is added to N handlers, add N handler-level progress tests (one per MCP tool) — otherwise a nil-request regression in the untested handler is silent, and the embedding pass this PR fixes is the longest step (minutes) with the highest cancellation risk.

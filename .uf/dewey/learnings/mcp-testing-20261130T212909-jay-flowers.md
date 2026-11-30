---
tag: mcp-testing
author: jay-flowers
category: gotcha
created_at: 2026-11-30T21:29:09Z
identity: mcp-testing-20261130T212909-jay-flowers
tier: draft
as_of: "dewey@b55b28603d0f4f9e70b0fee5371958f1911a8742"
---

Count-based negative assertions on asynchronously-delivered MCP notification logs are flake-prone. When testing that a call emits no notifications, comparing log-length before/after a sleep is unsound: the MCP client dispatches notifications/progress asynchronously and they can trail the CallTool result, so deliveries from a *previous* call in the same test can land after the baseline snapshot and masquerade as emissions from the call under test. Assert on notification identity instead — e.g., every notification in the log must still carry the previous call's progress token — which is immune to trailing deliveries and fails precisely when the call under test wrongly emits a notification (dewey PR #320, tools/progress_test.go).

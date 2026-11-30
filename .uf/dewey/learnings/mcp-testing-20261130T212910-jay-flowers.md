---
tag: mcp-testing
author: jay-flowers
category: pattern
created_at: 2026-11-30T21:29:10Z
identity: mcp-testing-20261130T212910-jay-flowers
tier: draft
as_of: "dewey@b55b28603d0f4f9e70b0fee5371958f1911a8742"
---

To test server-side MCP progress notifications in Go with the modelcontextprotocol go-sdk: build an in-memory client harness — mcp.NewInMemoryTransports(), srv.Connect on one end, and a client constructed with ClientOptions{ProgressNotificationHandler: handler} that records ProgressNotificationParams into a mutex-guarded slice. Register the real tool handler via mcp.AddTool, set a token with CallToolParams.SetProgressToken, call over the client, then poll the recorded log with a deadline (the client dispatches notifications asynchronously, so they can trail the CallTool result). This exercises the full handler → request → session → NotifyProgress wiring that direct handler calls with nil requests cannot reach (dewey tools/progress_test.go, PR #320).

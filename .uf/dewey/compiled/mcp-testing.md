---
topic: mcp-testing
tier: draft
compiled_at: 2026-12-27T23:33:45Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - mcp-testing-20261130T212909-jay-flowers
  - mcp-testing-20261130T212910-jay-flowers
  - mcp-testing-20261130T215546-jay-flowers
---

# mcp-testing

## Test progress through an in-memory client

Give each tool handler wired to report progress at least one in-memory client test that sets a progress token and verifies that notifications arrive [mcp-testing-20261130T215546-jay-flowers]. Direct handler tests that pass a nil `*mcp.CallToolRequest` cannot exercise the notification wiring: the reporter does nothing, and removing the wiring can leave the suite green because Go permits unused parameters [mcp-testing-20261130T215546-jay-flowers].

In Go, create paired transports with `mcp.NewInMemoryTransports()`, connect the server to one end with `srv.Connect`, and use the other end for a client configured with `ClientOptions{ProgressNotificationHandler: handler}` [mcp-testing-20261130T212910-jay-flowers]. Have the callback record `ProgressNotificationParams` in a mutex-guarded slice [mcp-testing-20261130T212910-jay-flowers]. Register the real tool handler with `mcp.AddTool`, set a token with `CallToolParams.SetProgressToken`, and invoke the tool through the client to exercise the full path from the handler and request through the session to `NotifyProgress` [mcp-testing-20261130T212910-jay-flowers]. Poll the log with a deadline rather than expecting notifications to be present when `CallTool` returns, because the client dispatches them asynchronously [mcp-testing-20261130T212910-jay-flowers].

## Make heartbeat-only tests deterministic

When a reporter never calls `step()`, it emits progress only on ticker ticks, so a fast fixture can finish without sending any notifications [mcp-testing-20261130T215546-jay-flowers]. Shorten the interval through the `progressHeartbeat` test seam and slow the wrapped workload—for example, inject a sleeping fake through `Distill.embedder`—so at least one heartbeat has time to fire [mcp-testing-20261130T215546-jay-flowers].

## Assert notification identity, not log length

When testing that a tool call emits no notifications, don't compare log lengths before and after a sleep: a notification from an earlier call can arrive after the baseline snapshot and be mistaken for one from the call under test [mcp-testing-20261130T212909-jay-flowers]. Instead, assert that every recorded notification still carries the previous call's progress token, so late deliveries from that call don't cause a false failure [mcp-testing-20261130T212909-jay-flowers].

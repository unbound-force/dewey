# Distill progress notifications

## Why

The first calibrated distill on the hub (run `20261130T162234-4795a2e3`, unbound-force vault, 49 themes) opened 7 rolling PRs. Then opencode's MCP client cancelled the `rolling_pr` call, about 4.5 minutes in, while the 8th PR was being created. One theme takes about 35 seconds (branch, articles, push, `gh pr create`), so any run with more than about 8 themes outlasts the client's request timeout.

The MCP TypeScript client that opencode uses calls tools with `resetTimeoutOnProgress: true`: the timeout restarts on every progress notification. Dewey's tools send none, so the whole call has to fit in one timeout window.

## What Changes

- New `tools/progress.go`: a `progressReporter` that sends `notifications/progress` for a tool call that carries a progress token. It sends a heartbeat every 30 seconds and a notification on every finished step. Progress increases with every notification; send errors are ignored. A call without a token, or a direct call with a nil request, gets a no-op reporter.
- `rolling_pr` reports progress after each theme ("N/M themes done (theme: state)"), with heartbeats in between.
- `group_learners` sends heartbeats while it embeds and groups.

## Capabilities

### New Capabilities

- Distill progress notifications: long `group_learners` and `rolling_pr` calls report MCP progress, so a client that resets its timeout on progress keeps them alive.

### Modified Capabilities

- None. Results, run artifacts, and tool inputs are unchanged.

## Impact

- `tools/progress.go` (new), `tools/distill_tools.go` (both handlers now use the request).
- Clients that do not send a progress token see no change.
- A single step that runs longer than the client's timeout is still covered by the heartbeat.

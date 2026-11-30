# Design: distill progress notifications

## Context

opencode 1.19 calls MCP tools with `callTool(..., {resetTimeoutOnProgress: true, onprogress, timeout})`. Passing `onprogress` makes the client attach a `progressToken` to the request. Every `notifications/progress` carrying that token restarts the timeout. Dewey's distill tools never notify, so their calls are bounded by a single timeout window.

## Decisions

- **Per-step notifications plus a heartbeat.** `rolling_pr` notifies after each theme, which is meaningful progress for a client that shows it. A 30-second heartbeat covers steps with no natural boundary: `group_learners`' embedding pass, and a single slow theme (a slow `gh` or `git push`). The heartbeat repeats the latest message. The reporter also notifies once at start, so the timeout resets the moment a long call begins.
- **Monotonic progress, no total.** MCP requires progress to increase with every notification, and heartbeats count as notifications. So `progress` is a send counter, and `total` is left unset rather than misreported. The message carries the human-readable "N/M themes done".
- **Advisory only.** Send errors are ignored, and the reporter never fails or slows the call. With no progress token, or with a nil request (the handler tests call handlers directly), the reporter is a no-op and starts no goroutine.
- **Injected tick source, no package state.** The 30-second interval is a constant. The reporter reads ticks from a channel, a real ticker in production and a test-driven channel in tests, so the tests are deterministic and share no mutable globals.
- **Not a per-call theme cap.** Limiting `rolling_pr` to K themes per call would also avoid the timeout, but it would change the tool contract, the command's loop, and the artifact semantics. Progress fixes the cause (a silent long call) without any contract change.

## Risks

- A client that does not reset its timeout on progress gets no benefit. The run artifact still records the finished themes (unchanged behavior).
- The heartbeat interval must stay under the client's timeout. opencode's observed window is several minutes, and 30 seconds leaves wide margin.

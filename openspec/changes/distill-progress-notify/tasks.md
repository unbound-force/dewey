# Tasks

## 1. Progress reporter

- [x] 1.1 Add `tools/progress.go`: `progressReporter` (`newProgressReporter`, `step`, `close`) with a 30-second heartbeat, strictly increasing progress, ignored send errors, and a no-op without a token or request.

## 2. Handlers

- [x] 2.1 `rolling_pr`: report progress after each finished theme (via `OnThemeDone`), with heartbeats between.
- [x] 2.2 `group_learners`: heartbeat while grouping.

## 3. Tests

- [x] 3.1 Heartbeat test with test-driven ticks: a start notification plus one per tick, with the call's token and strictly increasing progress.
- [x] 3.2 `rolling_pr` over an in-memory MCP client reports "1/2" and "2/2 themes done", with the call's token and strictly increasing progress.
- [x] 3.3 A nil request, or one without a session, is a no-op: no sender, no goroutine, nothing sent.
- [x] 3.4 `group_learners` over an in-memory MCP client notifies with the call's token.
- [x] 3.5 Over MCP, a call without a token gets no notifications.
- [x] 3.6 Failed sends do not stop later sends or fail the call.

## 4. Docs and verify

- [x] 4.1 Add a Recent Changes entry to `AGENTS.md`.
- [x] 4.2 Run the CI-equivalent checks from `.github/workflows/`.

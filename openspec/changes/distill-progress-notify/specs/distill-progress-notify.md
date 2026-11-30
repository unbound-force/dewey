# Distill progress notifications

## ADDED Requirements

### Requirement: Progress for long distill calls

When a `group_learners` or `rolling_pr` call carries an MCP progress token, the server MUST send `notifications/progress` with that token at least every 30 seconds until the call returns. `rolling_pr` MUST also send one after each finished theme, naming the theme and the count done. Progress values MUST strictly increase within a call. A call without a progress token MUST receive no progress notifications. A failed notification MUST NOT fail the call.

#### Scenario: Per-theme progress

- **GIVEN** a run whose grouping holds two themes
- **WHEN** a client calls `rolling_pr` with that run_id and a progress token
- **THEN** it receives a notification containing "1/2 themes done", then one containing "2/2 themes done", with increasing progress values

#### Scenario: Heartbeat during a slow step

- **GIVEN** a tool call that runs for several heartbeat intervals without finishing a step
- **WHEN** the call carries a progress token
- **THEN** the client receives a notification each interval, with the call's token and strictly increasing progress

#### Scenario: No token, no notifications

- **WHEN** a client calls the tool without a progress token
- **THEN** it receives no progress notifications, and the result is unchanged

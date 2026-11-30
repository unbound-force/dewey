---
tag: mcp-tool-design
author: jay-flowers
category: pattern
created_at: 2026-11-30T00:08:38Z
identity: mcp-tool-design-20261130T000838-jay-flowers
tier: draft
as_of: "dewey@1d7735f80a0dcb9b1524dc9c5067695cc64edcbe"
---

Staged MCP tools hand off cleanly through a server-side run file instead of the agent copying payloads between calls (dewey #295: ~2,000 identities relayed through the model lost entries, cut decisions to one per theme, and arrived as truncated JSON). The pattern that makes it safe and testable: scope records state under a short validated run_id (grammar-checked before path construction so it cannot traverse); every later stage pins the run to vault HEAD plus a content digest and refuses stale runs with a rescope instruction; the progress artifact is written before the first work unit and rewritten atomically after each via an OnThemeDone hook, so cancellation is testable deterministically (cancel inside the hook or a fake gh runner returning context.Canceled) with no sleeps or timing; legacy payload inputs are kept one release and refuse combination with run_id.

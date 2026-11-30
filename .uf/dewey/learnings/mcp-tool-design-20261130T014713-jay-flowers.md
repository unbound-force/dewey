---
tag: mcp-tool-design
author: jay-flowers
category: pattern
created_at: 2026-11-30T01:47:13Z
identity: mcp-tool-design-20261130T014713-jay-flowers
tier: draft
as_of: "dewey@321182f03cdff770a561ab0775fcd6d8b9b64ff5"
---

When an agent relays large payloads between MCP tool calls, the relay itself is a lossy channel: in unbound-force/dewey#295 the distiller copied ~2,000 learning identities plus per-theme members and decisions from one tool's result into the next call's arguments, and the model silently dropped an identity, cut decisions to one per theme, and sent truncated JSON; a 21-theme call then hit the MCP timeout after opening 11 PRs and recorded nothing. The fix pattern is server-side run state: the first tool records the payload to a scratch file under a short opaque id (path-grammar-validated so the id can never name a file outside the state directory, directory self-ignored via .gitignore so it never dirties the tree) and returns only the id; later stages read the payload by id and record their own output back; every later stage recomputes the anchors (vault HEAD pin plus a content digest of the recorded set, replaying caller-supplied bounds like backlog_from) and refuses a stale run pointing at the first tool; long-running final stages write their durable artifact before starting work and rewrite it atomically after each unit (an OnThemeDone-style hook plus ctx.Err() checks between units), so a cancelled or timed-out call still records exactly the units it finished, with status incomplete and the error.

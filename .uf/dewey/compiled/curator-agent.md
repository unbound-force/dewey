---
topic: curator-agent
tier: draft
compiled_at: 2026-12-27T23:28:14Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - curator-agent-20261111T201320-jay-flowers
  - curator-agent-20261111T201323-jay-flowers
  - curator-agent-20261111T201342-jay-flowers
---

# curator-agent

## Tool allowlists

OpenCode V1 agent-frontmatter `tools:` maps support glob keys such as `"server_*": false`, use the last matching rule, and preserve YAML mapping insertion order through the host's V1→V2 translation [curator-agent-20261111T201323-jay-flowers]. To enforce an allowlist, put the broad deny (`"dewey_*": false`) before the per-tool `true` entries so the specific allows take precedence [curator-agent-20261111T201323-jay-flowers]. The same ordering matters in nested `bash` permission maps [curator-agent-20261111T201323-jay-flowers].

If the host ignores glob keys, those entries have no effect: the agent retains its prior prompt-only privileges without gaining any, but the allowlist is not enforced [curator-agent-20261111T201323-jay-flowers]. Test the allow entries against the MCP tool registry by parsing the registrations in `server.go`, so a typo or rename cannot silently invalidate an entry while derived copies still agree [curator-agent-20261111T201323-jay-flowers].

## Runtime verification

Do not use `opencode run --agent` to verify a `mode: subagent` definition: it falls back to the default agent and emits only a stdout warning [curator-agent-20261111T201320-jay-flowers, curator-agent-20261111T201342-jay-flowers]. To check enforcement in subagent mode, spawn a throwaway `mode: subagent` agent through the task tool and have it report its toolset, or exercise the command that binds the agent end to end [curator-agent-20261111T201320-jay-flowers].

If the runtime acceptance matrix uses a primary-mode probe, keep the definition byte-identical except for `mode` and disclose that the result assumes permission evaluation is mode-independent [curator-agent-20261111T201320-jay-flowers, curator-agent-20261111T201342-jay-flowers]. Record subagent-path re-verification in a tracked task or issue, not just as a caveat in the matrix, and close it once the deployment path can be exercised end to end, for example by testing a `/dewey-distill` spawn [curator-agent-20261111T201342-jay-flowers]. If the installed `dewey` binary predates the `gate` subcommand, build the branch binary locally to unblock the end-to-end check [curator-agent-20261111T201320-jay-flowers].

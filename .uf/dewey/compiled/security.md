---
topic: security
tier: draft
compiled_at: 2026-12-27T23:38:03Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - security-20261102T212721-jay-flowers
  - security-20261110T235112-jay-flowers
  - security-20261111T020753-jay-flowers
  - security-20261111T020754-jay-flowers
  - security-20261111T211215-jay-flowers
  - security-20261112T123924-jay-flowers
---

# security

## Fail closed before reading configuration

A security gate’s verdict matrix must cover directory resolution and file existence checks, not just reading and parsing the file. [security-20261110T235112-jay-flowers] Refuse when neither `HOME` nor `XDG` is set and the config directory cannot be resolved, or when a non-`ENOENT` stat error, such as a permission-denied parent directory, prevents determining whether the file exists. [security-20261110T235112-jay-flowers] An unknown file state must not take the confirmed-absent branch, even if that branch would pass. [security-20261110T235112-jay-flowers]

## Verify the paths the consumer actually uses

Derive the candidate paths from the consumer’s actual load logic, verified against its source, rather than applying a configuration standard the consumer does not follow. [security-20261112T123924-jay-flowers] Check every candidate for conditions that require refusal: a clean file must never mask an offending or unverifiable one, and only the file the consumer actually loads should determine the reported state. [security-20261111T211215-jay-flowers, security-20261112T123924-jay-flowers]

Dewey’s `dewey gate auto-answer` previously resolved the plugin config XDG-first, but the plugin loads `join(homedir(), ".config", "opencode", "auto-question.jsonc")`, so a divergent `XDG_CONFIG_HOME` let the gate check the wrong file. [security-20261112T123924-jay-flowers] The fix in dewey #191 (PR #196) always checks the home path and uses it as authoritative for the reported list; a lexically distinct XDG path is checked only for conditions that would require refusal. [security-20261111T211215-jay-flowers] The gate refuses when `HOME` is unset, empty, or relative, even if XDG is set, because it cannot verify the consumer’s passwd-database fallback for resolving the home directory from the environment. [security-20261111T211215-jay-flowers, security-20261112T123924-jay-flowers]

Deduplicate constructed candidate paths by lexical comparison, not by `filepath.EvalSymlinks`: checking the same physical file twice is preferable to dropping a candidate whose symlink can be retargeted between comparison and read. [security-20261112T123924-jay-flowers]

## Reject JSON null explicitly

Go’s `encoding/json` can accept `null` without an unmarshaling error: a slice becomes nil and a string is left unchanged, so zero-valued destinations can make invalid input look like an empty list or entry. [security-20261111T020753-jay-flowers] Before unmarshaling, compare the trimmed `json.RawMessage` against the literal `null` at every relevant level: the root object, the target key’s value, and each array element. [security-20261111T020753-jay-flowers] Dewey’s `isJSONNull` in `gate.go` was added after review of PR #187 identified this gap. [security-20261111T020753-jay-flowers]

## Keep diagnostics free of credentials and injected verdicts

When rejecting a value that contains credentials, never echo the raw input; for a URL with embedded userinfo, render a sanitized scheme, host, and path or use a placeholder. [security-20261102T212721-jay-flowers] Audit the validation error and every diagnostic that prints the same field, including logs and doctor output, so the rejected credential does not reach stderr, CI logs, or tool error responses. [security-20261102T212721-jay-flowers]

Keep verdict lines tool-owned: strip control characters such as newlines, tabs, and escape characters from configuration-supplied text, and quote list entries with `strconv.Quote` before rendering them. [security-20261111T020754-jay-flowers] Dewey’s `renderGateVerdict`, `safeValue`, and `formatAgents` implement this pattern so a configured value cannot inject a fake `Auto-answer gate: PASS` line or corrupt terminal output. [security-20261111T020754-jay-flowers]

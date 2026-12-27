---
topic: injection-safety
tier: draft
compiled_at: 2026-12-27T23:33:04Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - injection-safety-20261109T160801-jay-flowers
  - injection-safety-20261109T165433-jay-flowers
  - injection-safety-20261111T204951-jay-flowers
---

# injection-safety

## Keep untrusted prose out of shell source

Apply the shell-safety rules to every new interpolated value: quoting is defense in depth, while character allowlists enforce the boundary for values with a restricted format [injection-safety-20261109T165433-jay-flowers].

A quoted heredoc prevents shell expansion inside its body, but a line that exactly matches the delimiter still ends the heredoc, and subsequent lines are interpreted as shell source [injection-safety-20261109T160801-jay-flowers, injection-safety-20261109T165433-jay-flowers]. A static delimiter published in the repository is therefore not a safety boundary for untrusted PR, review, or issue content [injection-safety-20261109T160801-jay-flowers]. Arbitrary prose such as findings, replies, and issue text cannot be constrained by a character allowlist without changing the content, so never interpolate it into a shell script body, even inside a quoted heredoc [injection-safety-20261109T165433-jay-flowers].

Write untrusted text to files using the host file-write tool, then use a fixed shell command with quoted arguments, such as `gh issue create --title "$(cat "$TITLE_FILE")" --body-file "$BODY_FILE"` [injection-safety-20261109T165433-jay-flowers]. The durable solution is an exec tool that takes an argument array without string interpolation, tracked in unbound-force #965 [injection-safety-20261109T165433-jay-flowers].

## Reuse the safe Git boundary

Dewey’s `anchorChecker` in `tools/lint_anchors.go` is the canonical boundary for passing evidence locators from untrusted Markdown frontmatter to local Git [injection-safety-20261111T204951-jay-flowers]. The `verify_candidates` implementation in issue #151 inherited these protections by reusing that boundary rather than implementing its own Git access [injection-safety-20261111T204951-jay-flowers].

- Validate revisions against `^[0-9a-fA-F]+$` at the eligibility gate, before passing them to Git, so an option-like `as_of` value cannot become a Git argument [injection-safety-20261111T204951-jay-flowers].
- Pass pathspecs after `--` and prefix each with `:(literal)` so glob characters and pathspec syntax in filenames are treated literally [injection-safety-20261111T204951-jay-flowers].
- Use `exec.CommandContext` with an argument list, never a shell [injection-safety-20261111T204951-jay-flowers].
- Pass `--no-ext-diff --no-textconv` to prevent repository-configured external diff drivers and text conversion filters from running [injection-safety-20261111T204951-jay-flowers].
- Limit each subprocess to 5s and the entire pass to 60s, honoring the request context between calls [injection-safety-20261111T204951-jay-flowers].

New consumers of untrusted evidence locators, including a potential doctor anchor pass, should reuse the same boundary [injection-safety-20261111T204951-jay-flowers]. The rule of three for extracting the pass runner itself is documented in `dewey-distill-verify-step`’s `design.md`, D2 [injection-safety-20261111T204951-jay-flowers].

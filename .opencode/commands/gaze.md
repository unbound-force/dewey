---
description: >
  Run Gaze quality analysis on a Go or external-analyzer project.
  Supports three modes: full (default), crap (CRAP scores only), and
  quality (test quality metrics only). Delegates to the gaze-reporter
  agent.
agent: gaze-reporter
---
<!-- scaffolded by gaze dev -->

<protect>
# Command: /gaze

## Description

Run Gaze quality analysis and produce a human-readable report.
Delegates to the `gaze-reporter` agent which runs the appropriate
`gaze` CLI commands, shows the Gaze-rendered report, and adds judgment.

## Usage

```
/gaze [--analysis-root <path>] [mode] [package-pattern]
```

`--analysis-root <path>` (optional) analyzes the tree at `<path>` —
for example, a review worktree holding a PR head — instead of the
working directory. The agent validates the directory and runs every
analysis there.

### Modes

| Mode | Description |
|------|-------------|
| (none) | Full report: CRAP + quality + classification + health assessment |
| `crap` | CRAP scores only |
| `quality` | Test quality metrics only |

### Examples

```
/gaze ./...                     # Full report on entire module
/gaze crap ./internal/store     # CRAP scores for one package
/gaze quality ./pkg/api         # Test quality for one package
/gaze crap                      # CRAP scores for ./... (default)
/gaze                           # Full report for ./... (default)
/gaze --analysis-root .uf/review-head/1 crap  # CRAP scores for a review worktree
```

## Instructions

Pass `$ARGUMENTS` to the `gaze-reporter` agent. The agent handles
mode parsing, binary resolution, analyzer/language detection (`.gaze.yaml`
then heuristic), command execution, and report formatting.

If no arguments are provided, the agent defaults to full mode with
the package pattern `./...`.
</protect>

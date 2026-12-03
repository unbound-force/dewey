---
tag: ci-parity
author: jay-flowers
category: gotcha
created_at: 2026-12-03T17:05:53Z
identity: ci-parity-20261203T170553-jay-flowers
tier: draft
as_of: "dewey@4dc66a3dfa9c731284cbd09fe3e83c286ea5eeb5"
evidence:
  - "dewey:.github/workflows/mega-linter.yml"
  - "dewey:.golangci.yml"
  - "session:uf.fix-ci-362"
---

The CI Parity Gate must include the lint leg, not just build/vet/test/gaze. MegaLinter runs golangci-lint (gofmt+goimports formatters) with APPLY_FIXES: all in commit mode, so a formatting violation on a PR branch gets a "[MegaLinter] Apply linter fixes" bot commit pushed AFTER council approval — an unreviewed post-approval change. `gofmt -l .` is a one-second local check; run it (and golangci-lint when available) before declaring CI parity. Validated on dewey PR #362: a whitespace-only gofmt violation (an edit that re-indented a block one tab too deep) slipped past build/vet/test-race/gaze parity, was caught by the review council (divisor-testing), and had to be fixed in a dedicated pre-push commit to keep the MegaLinter bot from landing an unreviewed commit on the approved branch.

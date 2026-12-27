---
topic: ci-parity
tier: draft
compiled_at: 2026-12-27T23:25:58Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - ci-parity-20261101T142558-jay-flowers
  - ci-parity-20261102T200559-jay-flowers
  - ci-parity-20261111T155452-jay-flowers
  - ci-parity-20261115T011852-jay-flowers
  - ci-parity-20261116T003744-jay-flowers
  - ci-parity-20261203T170553-jay-flowers
---

# ci-parity

## Use the workflow as the source of truth

For Dewey’s CI Parity Gate, verify quoted commands, thresholds, and coverage requirements against `.github/workflows/ci.yml`, not `AGENTS.md` or a command remembered from a previous run. [ci-parity-20261101T142558-jay-flowers, ci-parity-20261102T200559-jay-flowers]

The workflow’s **Gaze threshold gate** runs `gaze crap --format=json --coverprofile=coverage.out --max-crapload=48 --max-gaze-crapload=45 ./...` and imposes no coverage floor. [ci-parity-20261101T142558-jay-flowers, ci-parity-20261102T200559-jay-flowers] The `AGENTS.md` Build & Test example, `gaze report ./... --max-crapload=48 --max-gaze-crapload=18 --min-contract-coverage=70`, is a local AI-report invocation, not the CI gate. [ci-parity-20261101T142558-jay-flowers, ci-parity-20261102T200559-jay-flowers] Avoid relying on documentation cross-references that a refresh task in the same changeset will invalidate, as with T040 in 017. [ci-parity-20261102T200559-jay-flowers]

## Preserve exact commands and their inputs

When an OpenSpec `tasks.md` checkpoint claims to reproduce the exact Build, Vet, and Test steps, compare it verbatim with `.github/workflows/ci.yml`: `go build -v ./...`, `go vet ./...`, and `go test -race -v -count=1 -coverprofile=coverage.out ./...`. [ci-parity-20261111T155452-jay-flowers] A shortened test command such as `go test -race -count=1 ./...` does not generate `coverage.out`, leaving a deferred Gaze gate without its required input. [ci-parity-20261111T155452-jay-flowers] During spec review, diff any checkpoint labeled “exact” against the workflow instead of accepting a paraphrase. [ci-parity-20261111T155452-jay-flowers]

## Include lint before approval

Build, vet, race tests, and Gaze are not sufficient for CI parity: run `gofmt -l .` and, when available, golangci-lint before declaring parity. [ci-parity-20261203T170553-jay-flowers] MegaLinter runs golangci-lint with the gofmt and goimports formatters and `APPLY_FIXES: all` in commit mode, so a missed formatting issue can produce an unreviewed `[MegaLinter] Apply linter fixes` commit after council approval. [ci-parity-20261203T170553-jay-flowers] On Dewey PR #362, a one-tab indentation error passed build, vet, race tests, and Gaze; the review council caught it, and a dedicated pre-push commit fixed it before the bot could amend the approved branch. [ci-parity-20261203T170553-jay-flowers]

## Classify lint failures against the true merge base

In a fork checkout, baseline pre-flight findings against `merge-base(HEAD, upstream/main)`, not a default branch inferred from a potentially stale `origin/main`. [ci-parity-20261116T003744-jay-flowers] On 018-weekly-distill-automation, the fork’s `origin/main` was at `15f7eea`, before Dewey #146, making seven inherited findings look branch-caused; file comparison and blame at the upstream merge base `eb4720c` showed that all four flagged files were byte-identical there. [ci-parity-20261116T003744-jay-flowers]

For lint findings, if the flagged files are byte-identical at the true merge base, that establishes that the findings are pre-existing without requiring a worktree rerun. [ci-parity-20261116T003744-jay-flowers] To compare actual lint output, create a detached worktree under `/tmp` at the merge base, run the same command there, and diff the results. [ci-parity-20261115T011852-jay-flowers] Treat pre-existing and environmental failures as non-blocking for the change; only branch-caused failures enter the fix loop. [ci-parity-20261115T011852-jay-flowers]

As of 2026-11-14, Dewey main at `78170ea` had seven pre-existing staticcheck findings that made `golangci-lint run ./...` exit 1: two `QF1001` findings in `artifacts/contract_test.go` and `artifacts/enumerate_stash.go`, three `QF1012` findings in `tools/learning.go`, and two `SA1019` findings for the deprecated `types.StoreLearningInput.Tags` field in `tools/learning_test.go`. [ci-parity-20261115T011852-jay-flowers]

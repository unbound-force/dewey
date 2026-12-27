---
topic: ci-cd
tier: draft
compiled_at: 2026-12-27T23:25:42Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - ci-cd-20261115T135513-jay-flowers
  - ci-cd-20261125T230511-jay-flowers
  - ci-cd-20261128T000637-jay-flowers
---

# ci-cd

## Issue assignment in GitHub Actions

`gh issue create --assignee "@me"` resolves `@me` against the token’s identity, not the human who triggered the workflow. [ci-cd-20261115T135513-jay-flowers] The built-in `GITHUB_TOKEN` is an App installation token that cannot call `GET /user`, so the command can fail the step or assign the Actions bot, but it will not assign a human maintainer. [ci-cd-20261115T135513-jay-flowers]

When a workflow must assign an issue to a person, use `--assignee "${{ github.repository_owner }}"` if the repository owner is the intended person, or store the maintainer’s login in a repository variable. [ci-cd-20261115T135513-jay-flowers] Test the resolved assignee login rather than checking for the literal `@me` argument. [ci-cd-20261115T135513-jay-flowers] This issue surfaced in the shipped dewey-distill workflow template, whose dedup step used `@me` with `github.token`. [ci-cd-20261115T135513-jay-flowers]

## Reviewing action upgrades

A Dependabot upgrade of `actions/setup-go` from v5.x directly to v7.x inherits v6.0.0’s move from Node 20 to Node 24. [ci-cd-20261125T230511-jay-flowers] v7.0.0 added the ESM migration, and v7.1.0 added `go env` outputs and native Go version syntax. [ci-cd-20261125T230511-jay-flowers]

GitHub-hosted runners already support Node 24, so the major-version jump alone is not a defect; check the runtime requirement if the repository adopts self-hosted runners on an older image. [ci-cd-20261125T230511-jay-flowers] Keep the SHA pin (CI-001), verify that the version comment matches the tag (CI-003), and check that `build-and-test` passes on the PR head to confirm the pinned SHA resolves and installs the configured Go version. [ci-cd-20261125T230511-jay-flowers]

## Path-based CI skips

Before adding a path-based skip, check whether `build-and-test` is the only job that verifies invariants for files matched by the glob. [ci-cd-20261128T000637-jay-flowers] If it is, exclude those guarded subpaths from the skip or keep a lightweight guard job running on chore PRs. [ci-cd-20261128T000637-jay-flowers]

In dewey, a gh-hud toolkit rollout rule skips `build-and-test` when all changed files are under `.opencode/`. [ci-cd-20261128T000637-jay-flowers] But `cli_test.go` checks that the tracked `.opencode/agents/{curator,distiller}.md` mirrors are byte-identical to the embedded `deweyAgentDefinitions` payloads in `agents.go`, and also checks frontmatter shape and MCP allowlist parity. [ci-cd-20261128T000637-jay-flowers] A scaffold refresh that touches only `.opencode/` can therefore merge without running those tests and turn main red on the next push, blocking release preflight. [ci-cd-20261128T000637-jay-flowers]

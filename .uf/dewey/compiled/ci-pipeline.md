---
topic: ci-pipeline
tier: draft
compiled_at: 2026-12-27T23:26:29Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - ci-pipeline-20261124T235017-jay-flowers
  - ci-pipeline-20261124T235018-jay-flowers
  - ci-pipeline-20261128T000635-jay-flowers
---

# ci-pipeline

## Path detection: Run full CI when the diff is uncertain

A path detector that pipes `git diff` through exclusion and match filters fails open without `pipefail`: the last `grep` determines the pipeline status, so a failed diff caused by a missing or unreachable base or head SHA is reported as “no code changes,” just like an empty diff. [ci-pipeline-20261124T235017-jay-flowers] If the skipped job is the required check, the skip can satisfy branch protection and let the PR merge without a build or tests. [ci-pipeline-20261124T235017-jay-flowers]

Use `set -euo pipefail`, guard the base and head SHAs with `${VAR:?}`, and handle diff failure explicitly with `if ! changed=$(git diff ...)` rather than treating it as a no-match result. [ci-pipeline-20261124T235017-jay-flowers] Run full CI when the diff is empty. [ci-pipeline-20261124T235017-jay-flowers]

## Required gates: Plan for dependency outages

A fail-closed gate that is the sole required merge check must not rely on runtime fetches, such as PyPI installs or GitHub release downloads, without a documented break-glass path. [ci-pipeline-20261124T235018-jay-flowers] During an outage, reruns fail, and even a settings PR that would remove the requirement cannot merge because it must pass the same gate. [ci-pipeline-20261124T235018-jay-flowers]

Vendor the dependency or document the sanctioned bypass, such as an admin merge when `enforce_admins: false`; document how to recover rather than prescribing a rerun. [ci-pipeline-20261124T235018-jay-flowers]

## Reusable workflows: Keep skip guarantees auditable

Moving path detection from an in-repo workflow to a cross-owner reusable workflow pinned by SHA takes both the skip guarantees and the per-PR self-test that exercised them out of the repository’s audit trail. [ci-pipeline-20261128T000635-jay-flowers] The required gate still relies on that classification, so an upstream regression can silently send a code PR down a secrets-scan-only path that satisfies the aggregate required check without running a build or tests. [ci-pipeline-20261128T000635-jay-flowers]

Record the upstream guarantees and the location of the upstream tests in the PR body or `AGENTS.md`: verify the PR head and merge parents, diff with `--no-renames`, reject symlink and submodule modes, run full CI for an empty diff, and treat non-PR events as code changes. [ci-pipeline-20261128T000635-jay-flowers] Before relying on the new gate, verify that the first post-merge push to main still runs the full build and lint jobs. [ci-pipeline-20261128T000635-jay-flowers]

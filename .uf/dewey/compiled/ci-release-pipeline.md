---
topic: ci-release-pipeline
tier: draft
compiled_at: 2026-12-27T23:26:43Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - ci-release-pipeline-20261123T213803-jay-flowers
  - ci-release-pipeline-20261128T075131-jay-flowers
  - ci-release-pipeline-20261128T185136-jay-flowers
---

# ci-release-pipeline

## Availability and permissions

A commit SHA pin makes a cross-owner reusable workflow’s code immutable, but it does not guarantee availability: repository deletion, archival, privatization, or loss of access to the owner’s personal account can break every consumer’s release path. [ci-release-pipeline-20261123T213803-jay-flowers]
Review the pin alongside a documented recovery path, such as an organization-owned mirror or a plan to re-home the workflow. [ci-release-pipeline-20261123T213803-jay-flowers]
A single reusable-workflow call grants the union of its internal jobs’ permissions as an upper bound, so least privilege depends on the called workflow narrowing permissions for each job. [ci-release-pipeline-20261123T213803-jay-flowers]

## Reviewing reusable-workflow bumps

A SHA bump changes both the pinned commit and the caller–callee contract, including accepted `with:` inputs, mapped secrets, and the callee’s behavioral policy. [ci-release-pipeline-20261128T075131-jay-flowers]
Dependabot verifies the commit, but neither Dependabot nor normal build and test CI validates the contract or the callee’s behavior. [ci-release-pipeline-20261128T075131-jay-flowers]
Because the release pipeline does not run on pull requests, a renamed input may surface only after the release tag is created, while a changed merge policy may surface as an unexpected auto-merge. [ci-release-pipeline-20261128T075131-jay-flowers]
Scrutinize bumps across several pre-1.0 minor versions, such as `0.9.0` → `0.12.0`: those releases can contain breaking changes even though Dependabot’s auto-merge guard treats them as safe minor updates. [ci-release-pipeline-20261128T075131-jay-flowers]
For each bump, enumerate every forwarded input and mapped secret, verify each against the new callee, and confirm that the behavior still matches the policy documented in the caller’s header. [ci-release-pipeline-20261128T075131-jay-flowers]

## Pin provenance and comment-only changes

When multiple workflows pin the same commit, their comments should name the same tag; stale or inconsistent comments undermine rollback and pin verification even when the SHA is correct. [ci-release-pipeline-20261128T075131-jay-flowers, ci-release-pipeline-20261128T185136-jay-flowers]
For a comment-only change, search the entire repository for the exact SHA and verify that every workflow referencing it uses the same tag, not just the workflows changed in the pull request. [ci-release-pipeline-20261128T185136-jay-flowers]
For example, `ci.yml` and `mega-linter.yml` still said `# main, after v0.11.0`, while `release.yml` and `dependabot-automerge.yml` already said `# v0.12.0` for the same commit; updating the two stale comments brought all four callers into agreement. [ci-release-pipeline-20261128T185136-jay-flowers]

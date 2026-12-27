---
topic: release-pipeline
tier: draft
compiled_at: 2026-12-27T23:35:58Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - release-pipeline-20261123T192120-jay-flowers
  - release-pipeline-20261126T163735-jay-flowers
  - release-pipeline-20261126T174858-jay-flowers
  - release-pipeline-20261130T010037-jay-flowers
---

# release-pipeline

## Preserve the release workflow contract

When migrating to a shared reusable workflow, don’t assume the old `workflow_dispatch` inputs carry over: dewey’s move from `release.yml` to jflowers/ship’s `go-release.yml` dropped `allow_prerelease: true` without mapping it or confirming the new default [release-pipeline-20261123T192120-jay-flowers].

Before merging, inventory every input the old workflow forwarded, including `allow_prerelease`, `skip_*`, `ci_checks`, and `tag`, and verify that the new workflow accepts each one or that its removal is intentional and documented [release-pipeline-20261123T192120-jay-flowers]. This guards against silently losing documented capabilities such as prerelease support and the emergency-release bypass [release-pipeline-20261123T192120-jay-flowers].

Removing a secret from a SHA-pinned reusable-workflow caller changes a contract that PR CI does not exercise when the release workflow is `workflow_dispatch`-only [release-pipeline-20261130T010037-jay-flowers]. If only the callee defines whether the secret is required or optional, verify the fallback at the pinned SHA and update both the caller workflow’s header and the `AGENTS.md` CI/CD section in the same change so the documented secret set matches the mapping [release-pipeline-20261130T010037-jay-flowers]. Treat the first post-merge release dispatch as the verification step: confirm that signing, notarization, and the cask check pass before considering the changed contract proven [release-pipeline-20261130T010037-jay-flowers].

## Verify published artifacts without misreporting the release

Post-release install checks can turn a successful publication red: `go install` can encounter indexing lag at `proxy.golang.org` or `sum.golang.org` when resolving a fresh tag, and the cask install check depends on a macOS runner that exports `$HOMEBREW_PREFIX` [release-pipeline-20261126T163735-jay-flowers]. Before enabling these checks, confirm that the reusable workflow retries proxy resolution and that a verification failure is non-fatal to the already-tagged and published release [release-pipeline-20261126T163735-jay-flowers]. Name the post-release verification stage in both the workflow header and the `AGENTS.md` CI/CD section so maintainers can distinguish a failed check from a failed publication [release-pipeline-20261126T163735-jay-flowers].

A bare `<bin> version` smoke check proves only that the binary installs and the command exits successfully; a stale or incorrect artifact can still pass [release-pipeline-20261126T174858-jay-flowers]. Compare the reported version with the release tag after stripping a leading `v` from both values, for example with `sed 's/^v//'` [release-pipeline-20261126T174858-jay-flowers]. Dewey’s GoReleaser ldflags build can report `3.9.0`, while a build installed with `go install module@tag` can report `v3.8.1` because `resolveVersionFrom` returns the build-info value verbatim [release-pipeline-20261126T174858-jay-flowers].

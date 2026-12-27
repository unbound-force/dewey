---
topic: ci-path-gating
tier: draft
compiled_at: 2026-12-27T23:26:17Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - ci-path-gating-20261124T181026-jay-flowers
  - ci-path-gating-20261124T191312-jay-flowers
  - ci-path-gating-20261124T204443-jay-flowers
---

# ci-path-gating

## Distinguish an empty diff from a failed diff

Piping `git diff` into `grep -q .` inside an `if` can send a diff failure to the same false branch as a successful diff with no matching paths, with or without `pipefail` [ci-path-gating-20261124T181026-jay-flowers]. Because the pipeline is the `if` condition, `set -e` does not stop the script, so a diff error can produce `code=false` and skip the expensive jobs [ci-path-gating-20261124T181026-jay-flowers].

Capture the diff output in a standalone assignment under `set -e`, or check the diff command’s exit status explicitly, and branch on the output only after the diff succeeds [ci-path-gating-20261124T181026-jay-flowers]. Add a regression test that forces the diff to fail and asserts that the detection job exits nonzero [ci-path-gating-20261124T181026-jay-flowers].

## Coordinate path gating with branch protection

A failing detection job does not block a merge if branch protection requires only a downstream job that detection causes to be skipped: the skipped job satisfies the same-name required check [ci-path-gating-20261124T191312-jay-flowers, ci-path-gating-20261124T204443-jay-flowers].

When gating a currently required job on path detection, land the gate, the required aggregate check (`ci-ok`), and the always-on secret scan in the same merge [ci-path-gating-20261124T204443-jay-flowers]. Add the aggregate as an additional required check at merge time, then remove the old requirement only after verifying the aggregate [ci-path-gating-20261124T191312-jay-flowers]. If the old job must remain the only required check during the transition, make it run and fail when detection fails rather than letting it be skipped [ci-path-gating-20261124T191312-jay-flowers].

Verify that the PR’s actual changed-files list includes the `settings.yml` edit; design prose is not evidence that the branch-protection change ships with the gate [ci-path-gating-20261124T204443-jay-flowers].

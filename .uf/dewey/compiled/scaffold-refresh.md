---
topic: scaffold-refresh
tier: draft
compiled_at: 2026-12-27T23:37:23Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-refresh-20261109T160807-jay-flowers
  - scaffold-refresh-20261109T160808-jay-flowers
  - scaffold-refresh-20261109T160810-jay-flowers
  - scaffold-refresh-20261109T160811-jay-flowers
  - scaffold-refresh-20261109T165429-jay-flowers
  - scaffold-refresh-20261109T165431-jay-flowers
  - scaffold-refresh-20261109T165436-jay-flowers
  - scaffold-refresh-20261110T194910-jay-flowers
---

# scaffold-refresh

## Reconcile repo-local policy before merging

Treat a `uf init` scaffold refresh as a policy change, not just a file sync: it redeploys commands, plugins, and `.gitignore`, but leaves the repo's user-owned `AGENTS.md` untouched [scaffold-refresh-20261109T160808-jay-flowers]. Diff the incoming policy-bearing assets against the target repo's `AGENTS.md`, and reconcile any changes to artifact lifecycle or config tracking in the same PR [scaffold-refresh-20261109T160811-jay-flowers, scaffold-refresh-20261109T165429-jay-flowers]. Check that every cited section exists in the consuming repo's `AGENTS.md`, not just in the upstream meta-repo [scaffold-refresh-20261109T160808-jay-flowers, scaffold-refresh-20261109T160811-jay-flowers].

In dewey PR #167, the refreshed `uf.unleash`, `uf.finale`, and `uf.address-feedback` commands switched from the repo's documented direct-commit practice to leaving learnings untracked on feature branches and publishing them to main through a separate `chore/dewey-learnings-*` PR [scaffold-refresh-20261109T160807-jay-flowers, scaffold-refresh-20261109T165429-jay-flowers]. The commands cited a “Commit scope rule” that dewey's `AGENTS.md` did not contain, and there was no wired publishing path, leaving untracked artifacts in `.uf/dewey/learnings/` vulnerable to removal by `git clean -fd` [scaffold-refresh-20261109T165429-jay-flowers]. The same refresh made `.gitignore` treat `.uf/dewey/config.yaml` as per-developer config even though `AGENTS.md` described it as a Git-tracked, shareable per-vault config [scaffold-refresh-20261109T160807-jay-flowers, scaffold-refresh-20261109T160811-jay-flowers].

## Audit repo-local callers when tool contracts change

Before merging a refresh, grep `.opencode/commands` and `.opencode/skills` for every tool whose input contract changed, including callers outside the scaffold-managed set [scaffold-refresh-20261109T160810-jay-flowers]. In dewey PR #167, the uf-workflow `git_push` tool gained a required `branch` argument and a `BRANCH_MISMATCH` refusal, but the repo-local `dewey-publish.md` still documented an argument-less invocation [scaffold-refresh-20261109T160810-jay-flowers]. Its raw `git push <remote> <branch>` fallback still worked [scaffold-refresh-20261109T160810-jay-flowers].

## Fix managed assets at the upstream source

Scaffold-managed assets under `.opencode/`—commands, plugins, libraries, and schemas—are tool-owned; the next `uf init` can silently overwrite local fixes with the canonical upstream versions, reintroducing the defect across consuming repos [scaffold-refresh-20261109T165431-jay-flowers, scaffold-refresh-20261109T165436-jay-flowers]. Land security, correctness, and policy fixes in the canonical unbound-force scaffold source [scaffold-refresh-20261109T165431-jay-flowers, scaffold-refresh-20261109T165436-jay-flowers]. If an interim local fix is necessary, document the divergence in the PR body, track the upstream issue or PR, and verify on the next refresh that the incoming asset contains the fix [scaffold-refresh-20261109T165431-jay-flowers, scaffold-refresh-20261109T165436-jay-flowers].

For a repeated instruction pattern, grep `.opencode/commands` and inventory every occurrence before fixing it [scaffold-refresh-20261109T165431-jay-flowers]. For example, the quoted-heredoc filing pattern appeared as `TITLE_EOF`, `BODY_EOF`, and `REPLY_EOF` in `uf.address-feedback.md`, and as `COMMENT_EOF` and `CHILD_EOF` in `uf.triage-issue.md` [scaffold-refresh-20261109T165431-jay-flowers].

## Verify referenced schemas in the consuming checkout

When refreshed command prose references a new artifact schema version, deploy the matching schema file in the same change [scaffold-refresh-20261110T194910-jay-flowers]. During review, glob for every schema path referenced by the refreshed commands in the consuming repo's checkout; finding the file upstream does not establish that it was deployed [scaffold-refresh-20261110T194910-jay-flowers].

Dewey PR #177 bumped feedback-triage to 1.1.0 and referenced `schemas/feedback-triage/v1.1.0.schema.json`, but `.uf/schemas/` still had no `feedback-triage/` directory [scaffold-refresh-20261110T194910-jay-flowers]. As a result, the new `file`/`reply` decision enum, `filed_issue_number` and `filed_issue_url` fields, and filed/replied counts could not be validated locally against the referenced schema [scaffold-refresh-20261110T194910-jay-flowers].

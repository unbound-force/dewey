---
topic: scaffold-governance
tier: draft
compiled_at: 2026-12-27T23:37:06Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-governance-20261109T160802-jay-flowers
  - scaffold-governance-20261110T162749-jay-flowers
  - scaffold-governance-20261110T194915-jay-flowers
  - scaffold-governance-20261110T194920-jay-flowers
  - scaffold-governance-20261110T194922-jay-flowers
---

# scaffold-governance

## Policy and cross-references

Rerunning `uf init` deploys meta-repo policy into consuming repos, but their user-owned `AGENTS.md` may still document the opposite practice. [scaffold-governance-20261109T160802-jay-flowers]
When a refreshed command or tool cites a named section, such as the Commit scope rule in `AGENTS.md`, verify that the section exists in the consuming repo; otherwise the reference can silently dangle. [scaffold-governance-20261109T160802-jay-flowers]
Dewey PR #167 (`chore/uf-scaffold-refresh`) illustrated this risk when the scaffold reversed its learnings policy to prohibit committing learnings on feature branches. [scaffold-governance-20261109T160802-jay-flowers]

## Local security exceptions

If a refresh must include a local security fix to a tool-owned file, record the file, commit, and behavior change in the PR body, file the durable fix upstream, and let the next refresh bring the consumer back into sync. [scaffold-governance-20261110T162749-jay-flowers]
Dewey PR #167 carried such an exception in commit `a6b988b`, with the durable fix tracked in unbound-force/unbound-force#1011. [scaffold-governance-20261110T162749-jay-flowers]
The interim fix moved writes of untrusted text from shell heredocs to host file-write-tool instructions and left only fully quoted `gh` invocations in the shell. [scaffold-governance-20261110T162749-jay-flowers]
Quoting a heredoc delimiter does not prevent a line that exactly matches it from ending the heredoc. [scaffold-governance-20261110T162749-jay-flowers]
Preserve the approval gate and extend its preview to show the issue title and body before posting. [scaffold-governance-20261110T162749-jay-flowers]

## Verification and upstream test provenance

The deployed `.opencode` scaffold has no local test infrastructure: the 14 modules under `.opencode/lib/` and the plugin directories contain no test files, and `.opencode/package.json` has no test script or development dependencies. [scaffold-governance-20261110T194915-jay-flowers]
The consuming repo’s Go build and tests and MegaLinter CI do not exercise the scaffold TypeScript, so a comment such as “pinned by golden tests” in `feedback-replies.ts` cannot be verified locally; those tests live in the upstream unbound-force repo. [scaffold-governance-20261110T194915-jay-flowers]
Require the PR body to identify the upstream change that carries the DE-007 seam tests for the registration surface, golden output shapes, and cache round-trips. [scaffold-governance-20261110T194915-jay-flowers]
Do not add local tests for tool-owned scaffold files; they create divergence that the next refresh can overwrite. [scaffold-governance-20261110T194915-jay-flowers]

## Referenced files and schemas

Review refreshed command and pack assets for every backticked repo-relative path, and verify each path in the consuming repo rather than relying on the diff alone. [scaffold-governance-20261110T194920-jay-flowers]
Use direct directory reads for paths under `.opencode` and `.uf`, because glob patterns in this environment do not traverse those hidden directories. [scaffold-governance-20261110T194915-jay-flowers]
In Dewey PR #177, Phase 4.7 of `.opencode/commands/uf.address-feedback.md` cited schema 1.1.0 at `schemas/feedback-triage/v1.1.0.schema.json`, but the consuming repo had no `schemas/` directory and the refresh deployed no schema, leaving only the inline JSON example to describe the artifact’s shape locally. [scaffold-governance-20261110T194920-jay-flowers, scaffold-governance-20261110T194922-jay-flowers]
The same convention already left an unresolved reference to `schemas/model-matrix/v1.schema.json` in `.opencode/lib/model-matrix.ts:78`. [scaffold-governance-20261110T194920-jay-flowers]
List dangling references in the PR body’s known issues and file the durable fix upstream: either deploy the schema as a scaffold asset or cite a location that resolves upstream, rather than editing byte-identical scaffold assets locally. [scaffold-governance-20261110T194920-jay-flowers, scaffold-governance-20261110T194922-jay-flowers]

---
topic: content-pipeline
tier: draft
compiled_at: 2026-12-27T23:27:44Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - content-pipeline-20261102T221801-jay-flowers
  - content-pipeline-20261102T231429-jay-flowers
  - content-pipeline-20261104T164825-jay-flowers
  - content-pipeline-20261104T173148-jay-flowers
  - content-pipeline-20261107T155434-jay-flowers
  - content-pipeline-20261107T162516-jay-flowers
  - content-pipeline-20261107T200429-jay-flowers
  - content-pipeline-20261107T201348-jay-flowers
  - content-pipeline-20261108T233347-jay-flowers
  - content-pipeline-20261109T001949-jay-flowers
  - content-pipeline-20261110T153318-jay-flowers
  - content-pipeline-20261110T162745-jay-flowers
  - content-pipeline-20261110T190954-jay-flowers
  - content-pipeline-20261111T000520-jay-flowers
  - content-pipeline-20261111T020804-jay-flowers
  - content-pipeline-20261111T021218-jay-flowers
  - content-pipeline-20261111T034104-jay-flowers
  - content-pipeline-20261111T145109-jay-flowers
  - content-pipeline-20261111T145943-jay-flowers
  - content-pipeline-20261111T153248-jay-flowers
  - content-pipeline-20261111T191849-jay-flowers
  - content-pipeline-20261111T194152-jay-flowers
  - content-pipeline-20261111T202615-jay-flowers
  - content-pipeline-20261111T204959-jay-flowers
  - content-pipeline-20261111T211221-jay-flowers
  - content-pipeline-20261111T224152-jay-flowers
  - content-pipeline-20261112T123926-jay-flowers
  - content-pipeline-20261112T190025-jay-flowers
---

# content-pipeline

## Plan for docs, blog, and tutorial coverage

Dewey’s website content convention covers three channels: documentation sync, blog, and tutorial; the goal is to track every affected website surface, not to file three new issues [content-pipeline-20261104T164825-jay-flowers, content-pipeline-20261112T190025-jay-flowers]. File Dewey feature blog and tutorial issues in `unbound-force/website`, where the content is produced, rather than in the code repository [content-pipeline-20261102T231429-jay-flowers].

Use the OpenSpec proposal’s Impact section to address each channel and give it an explicit task or a deliberate decline, especially for new MCP tools and workflow gate changes [content-pipeline-20261111T145109-jay-flowers]. Put an explicit website docs-sync task in the `tasks.md` docs phase when the proposal changes a user-facing contract, including tool inputs, results, wiring, or registrations; a README task does not substitute for it [content-pipeline-20261108T233347-jay-flowers]. Treat changes to `dewey doctor` output as user-facing format changes too: PR #158 initially omitted documentation tasks when it rerouted Vertex embedding diagnostics away from Ollama [content-pipeline-20261107T155434-jay-flowers].

Turn off-diff commitments in `design.md` into checkboxes in the `tasks.md` docs phase so they have an owner and survive implementation and review fixes [content-pipeline-20261111T000520-jay-flowers]. Track a blog determination separately from docs sync when both are promised; recording a docs issue does not establish that the blog action happened [content-pipeline-20261111T000520-jay-flowers].

## Reuse tracking issues without losing scope

Before deciding what to file, search `unbound-force/website` for open issues matching the feature and check adjacent content for wording the change would invalidate [content-pipeline-20261111T204959-jay-flowers, content-pipeline-20261112T190025-jay-flowers]. When an open issue already tracks the same documentation surface, add a scoped comment rather than filing a near-duplicate; the comment must identify the feature change, the affected pages, and what needs updating [content-pipeline-20261102T231429-jay-flowers]. For follow-ups to an already tracked capability, confirm the issues are open and use dated addenda that name the change and its user-facing delta [content-pipeline-20261111T191849-jay-flowers].

Extend every matching docs, blog, and tutorial issue, or record a per-issue determination explaining why the change is below threshold; a docs comment alone leaves sibling content writers with an outdated brief [content-pipeline-20261111T204959-jay-flowers, content-pipeline-20261111T224152-jay-flowers]. For a below-threshold refinement, post the determination and rationale on the open sibling issue so reviewers can verify that the channel was considered without requiring a new filing [content-pipeline-20261111T021218-jay-flowers, content-pipeline-20261111T034104-jay-flowers, content-pipeline-20261112T123926-jay-flowers]. If the plan depends on existing issues remaining open, make the closed-issue fallback cover every channel the open-case plan covers, or explicitly decide why docs-only sync suffices [content-pipeline-20261111T153248-jay-flowers].

Apply this by surface, not by issue count: explicit-supersession-in-compile filed docs issue website#409 and blog issue website#410, then extended the still-unwritten tutorials tracked in website#376 and website#393 rather than filing another tutorial issue [content-pipeline-20261112T190025-jay-flowers]. If source documentation is reworded after a sync issue is filed, refresh the issue body in the same change so the website author does not inherit the pre-review wording [content-pipeline-20261107T201348-jay-flowers].

## Record evidence and verify it each round

Record the cross-repo issue number or URL on the completed `tasks.md` line, whether the task filed a new issue or reused an existing one; the reference gives reviewers an offline audit trail and helps prevent later duplicate filings [content-pipeline-20261102T221801-jay-flowers, content-pipeline-20261111T020804-jay-flowers]. For an existing issue, state the action taken and capture the exact comment URL or ID for each addendum or determination; record the rationale for deliberately not filing a new issue [content-pipeline-20261111T020804-jay-flowers, content-pipeline-20261111T191849-jay-flowers, content-pipeline-20261112T190025-jay-flowers]. Mirror the website issue references and actions in the `AGENTS.md` Recent Changes bullet so the linkage is visible without opening the spec task list [content-pipeline-20261111T211221-jay-flowers].

A checked box, a citation to the established pattern, or an “all findings fixed” summary is not proof of work that lives outside the diff [content-pipeline-20261102T231429-jay-flowers, content-pipeline-20261104T164825-jay-flowers, content-pipeline-20261111T194152-jay-flowers]. Recheck the content artifacts against the convention in every review round: PRs #145 and #156 modeled only docs sync and missed blog and tutorial coverage, while the initial gate-config-path-parity review found all three legs modeled and checked off but no comment IDs recorded [content-pipeline-20261104T164825-jay-flowers, content-pipeline-20261107T162516-jay-flowers, content-pipeline-20261111T194152-jay-flowers]. The `dewey doctor` correction illustrates the repair: PR #158 added website#389 to its documentation task, giving the next reviewer a direct lookup [content-pipeline-20261107T200429-jay-flowers].

When tracker access is available, use `gh issue view` or `gh issue list` to verify the live record, and use `gh issue view --comments` to confirm that an addendum or determination exists and covers the change [content-pipeline-20261102T231429-jay-flowers, content-pipeline-20261111T020804-jay-flowers]. Check the expected title and labels for new filings, and check state, label, and comment presence when the disposition depends on an open issue [content-pipeline-20261102T231429-jay-flowers, content-pipeline-20261111T021218-jay-flowers]. For cross-repo follow-ups, read the issue body before calling a residual finding covered or uncovered: in Dewey PR #167, the body of unbound-force/unbound-force#1011 established that the upstream issue covered both files, not just the one apparent from the local review context [content-pipeline-20261110T162745-jay-flowers].

`gh issue view --json comments` may expose GraphQL node IDs rather than the numeric REST IDs captured when comments were posted [content-pipeline-20261111T202615-jay-flowers]. If the reviewer cannot use `gh api`, match the recorded action to the comment by change-specific content, clustered timestamps, and uniqueness on each issue; a different ID format is not itself a coverage gap [content-pipeline-20261111T202615-jay-flowers].

## Keep local docs and MCP discovery in sync

For MCP behavior changes, explicitly task the four client-facing surfaces: README tool-table rows, `jsonschema` description tags on `types/tools.go` input structs, hand-written registration descriptions in `server.go`, and the website docs-sync issue [content-pipeline-20261110T190954-jay-flowers]. Update the handler method’s GoDoc alongside the registry description when checks, findings, or fix semantics change; updating nearby constructor and type comments does not update the handler’s contract [content-pipeline-20261110T153318-jay-flowers]. Review the registry wording even when the implementation diff does not touch `server.go`: MCP clients see that wording in their tool list, and PR #160 left `semantic_search` described as cosine-ranked after the default became validity-weighted [content-pipeline-20261110T190954-jay-flowers].

Scope docs work by changed code paths, not just the tool names in the proposal [content-pipeline-20261109T001949-jay-flowers]. When a shared helper such as `toSemanticResults` changes, verify the output contract for every caller—including `semantic_search`, `similar`, and `semantic_search_filtered`—and enumerate the affected README rows, helper GoDoc, and spec delta requirements in the task [content-pipeline-20261109T001949-jay-flowers]. When a change reverses documented behavior, search the tasked files for the old claim and name its correction explicitly; adding compile citations and coverage, for example, would not remove the old claim that newer facts replace older ones [content-pipeline-20261111T145943-jay-flowers].

If the PR commits `.uf/dewey/manifest.md`, run `dewey manifest` after the final code changes of the last fix round [content-pipeline-20261104T173148-jay-flowers]. Compare the generated tool descriptions against the live registrations in `server.go`; a description that exists only in the manifest is stale [content-pipeline-20261104T173148-jay-flowers].

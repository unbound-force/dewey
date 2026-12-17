---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-17T15:40:45Z
identity: ci-cd-20261217T154045-jay-flowers
tier: draft
as_of: "dewey@508d564252e4d85f79b17b159901c4f679393213"
---

A repo-wide name/pattern ban enforced by a git-grep CI guard greps the full merge tree on its own introducing PR, so the scrub must be verified complete before merge: run the guard's own case-insensitive pattern over the working tree and confirm every remaining match falls inside a diff hunk (dewey quick/name-scrub: 76 matches across 27 files, all inside hunks; leftovers hide in paths excluded from earlier manual sweeps — specs/, openspec/changes/, .uf/dewey/learnings/ — and in agent-generated learnings, which organically contain tool names). Separately, a guard merged as a standalone workflow without wiring is detection-only: the required check lives in a cross-repo safe-settings ruleset, a separate workflow's job cannot join CI OK's needs, and auto-merge (enabled; learnings paths deliberately unowned) can merge a PR whose only red check is the guard. Either fold the job into ci.yml and add it to ci-ok's needs, or add the check to the ruleset and document the admin step in-repo the way the code-owner ruleset note does — otherwise the guard's teeth depend on a settings edit nobody recorded.

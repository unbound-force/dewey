---
topic: spec-review
tier: draft
compiled_at: 2026-12-27T23:39:44Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - spec-review-20261101T142556-jay-flowers
  - spec-review-20261102T200554-jay-flowers
  - spec-review-20261102T200555-jay-flowers
  - spec-review-20261102T203731-jay-flowers
  - spec-review-20261102T203733-jay-flowers
  - spec-review-20261102T203739-jay-flowers
  - spec-review-20261102T203741-jay-flowers
  - spec-review-20261110T234651-jay-flowers
  - spec-review-20261111T000553-jay-flowers
  - spec-review-20261111T000555-jay-flowers
  - spec-review-20261111T141430-jay-flowers
  - spec-review-20261111T145046-jay-flowers
  - spec-review-20261111T153257-jay-flowers
  - spec-review-20261111T153259-jay-flowers
  - spec-review-20261111T155449-jay-flowers
  - spec-review-20261115T055905-jay-flowers
---

# spec-review

## Verify Cross-References Against the Named Artifact

Resolve every labeled citation in the document it names, not just anywhere in the spec suite: in `specs/017-openai-compatible-providers`, “research.md D1” should have pointed to `R1` in `research.md`, because `D1` was a design-decision label in `plan.md` [spec-review-20261102T203731-jay-flowers].

Treat repository precedents as factual claims: verify that cited config paths, maps, test names, and workflow commands exist and say what the design claims; a citation to an `external_directory` map in `.opencode/opencode.json` was wrong because the config lived at root `opencode.json` and contained no such map [spec-review-20261111T153259-jay-flowers].

When a task lists exact edits by line number, check both the current line content and whether every intended edit is accounted for; prefer a content anchor such as “the paragraph beginning …” if the lines are likely to drift [spec-review-20261111T145046-jay-flowers]. In `dewey-distill-verify-step` task 4.1, labeling README line 765 as the pipeline description left both the allowlist paragraph at that line and the actual pipeline paragraph at line 763 without correctly specified edits [spec-review-20261111T145046-jay-flowers].

When a Non-Goal says deferred work is recorded as a follow-up, verify the entry in `tasks.md` and check what the deferral leaves inconsistent [spec-review-20261101T142556-jay-flowers]. In `mcp-internal-store-access`, the promised follow-up for the `query_properties`/`FindByProperty` store merge was missing: `list_pages(has_property=...)` gained store visibility through the `GetAllPages` merge, while `query_properties` remained store-blind [spec-review-20261101T142556-jay-flowers].

## Reconcile the Whole Changeset After Fixes

After a fix round, search sibling artifacts for citations to one another and to repository documents such as `AGENTS.md`, `README.md`, and `ci.yml`; verify that the cited content still exists after all fixes are applied together [spec-review-20261102T200554-jay-flowers]. When a stale value is removed or reworded, search for the value itself as well as its old attribution: dropping the citation does not make a retained threshold valid [spec-review-20261102T203733-jay-flowers, spec-review-20261102T203739-jay-flowers]. In spec 017, quickstart §4 retained a 70 percent contract-coverage expectation even though `T040` removed its sole documented source from `AGENTS.md` to match CI, which passed no coverage floor to Gaze; that left `T043` with an expected outcome it could no longer verify against repository policy [spec-review-20261102T200554-jay-flowers, spec-review-20261102T203733-jay-flowers, spec-review-20261102T203739-jay-flowers].

Review the result of archiving pending sibling OpenSpec changes together: if a new mandate invalidates a premise in a sibling requirement, an `ADDED` requirement alone leaves both statements in the merged spec [spec-review-20261111T153257-jay-flowers]. Before either change archives, reconcile the text through a `MODIFIED` requirement with a Previously paragraph, an amendment to the pending sibling delta, or an explicit reconciliation task in the new change [spec-review-20261111T153257-jay-flowers].

## Check What Validation Actually Exercises

Trace each quickstart command to the code path it invokes before accepting the expected outcome [spec-review-20261102T200555-jay-flowers]. `dewey status` opens SQLite directly and never constructs the embedding provider, so use `dewey doctor` to probe the embedding layer or `dewey serve` to exercise provider startup when validating degradation [spec-review-20261102T200555-jay-flowers].

Require deterministic stub coverage for each distinct contract branch that otherwise appears only in an optional live smoke test, and name each branch explicitly in the test task [spec-review-20261102T203741-jay-flowers]. In spec 017, `T014` pinned only the `401`/`403` probe reason that names environment variables when no key is resolved; the separate “verify the key” reason for a resolved key was covered only by a live test [spec-review-20261102T203741-jay-flowers].

For a `MODIFIED` requirement, compare the replacement against the original refusal conditions, verification steps, output contract, and every scenario; a wholesale rewrite can silently weaken the contract [spec-review-20261111T155449-jay-flowers]. Verify claims about test compatibility in the test source by checking the actual injection seams and asserted substrings [spec-review-20261111T155449-jay-flowers]. In `gate-config-path-parity`, the rewrite preserved all 11 `CA-FR-007` scenarios and every refusal condition; `gate_test.go:197` pinned “config directory” in the refusal reason, and no existing test exercised absolute divergent XDG-first resolution [spec-review-20261111T155449-jay-flowers].

## Specify Edge Cases and Eligibility Outcomes

For a compare-and-swap guard on a JSON key, reconcile the predicate with what a losing caller must report: `COALESCE(json_extract(properties,'$.key'),'') = ''` can treat wrong-type values as claimed even though the warning contract can report only a non-empty string [spec-review-20261110T234651-jay-flowers]. Enumerate absent and empty shapes as well as wrong types; route numbers, booleans, objects, and arrays to the same fail-closed hard-error branch as undecodable properties, require comma-ok extraction rather than an unchecked assertion, and give each wrong type its own test row [spec-review-20261110T234651-jay-flowers].

Do not collapse every false result from an eligibility predicate into a benign outcome such as `no_anchors`: superseded or historical validity, over-limit evidence, unparseable properties, and a wrong-repo pin are not equivalent to an absent pin [spec-review-20261111T141430-jay-flowers]. Check the downstream mutation too: if `promote` checks only `tier == draft`, give ineligible candidates a reason-bearing `skipped` result or keep them out of the promotable queue so superseded content cannot slip through review [spec-review-20261111T141430-jay-flowers].

## Check Dependencies, Upgrade Paths, and Permissions

If a change requires JSONC support while promising no new module dependencies, check for an existing parser; if there is none, explicitly task a standard-library-only normalizer for comments and trailing commas, which Go’s `encoding/json` rejects [spec-review-20261111T000553-jay-flowers].

In a compatibility scenario that varies dependency presence, state every artifact prerequisite enforced by sibling requirements so the same fixture does not have contradictory expected outcomes [spec-review-20261111T000555-jay-flowers]. If scaffolding never overwrites existing files, require an explicit upgrade or migration task rather than assuming existing adopters will receive the change [spec-review-20261111T000555-jay-flowers].

For an unattended agent, map each pipeline verb to a concrete allowlisted capability: scope read, branch write, PR creation and update, and push [spec-review-20261115T055905-jay-flowers]. An unmapped verb leaves the pipeline unimplementable as specified without widening the allowlist or inventing an execution path later [spec-review-20261115T055905-jay-flowers].

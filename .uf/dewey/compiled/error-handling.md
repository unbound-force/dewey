---
topic: error-handling
tier: draft
compiled_at: 2026-12-27T23:31:45Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - error-handling-20261105T141100-jay-flowers
  - error-handling-20261107T155956-jay-flowers
  - error-handling-20261107T162511-jay-flowers
  - error-handling-20261107T162514-jay-flowers
  - error-handling-20261109T010607-jay-flowers
  - error-handling-20261109T012128-jay-flowers
  - error-handling-20261109T012130-jay-flowers
  - error-handling-20261109T012132-jay-flowers
  - error-handling-20261109T015624-jay-flowers
  - error-handling-20261111T011024-jay-flowers
---

# error-handling

## Fail closed when decoding JSON

On a read-modify-write path, stop if `json.Unmarshal` returns an error: writing a reconstructed map back to a whole-document column can silently erase the original fields [error-handling-20261105T141100-jay-flowers]. A successful decode is not enough to make a map writable: unmarshaling JSON `null` sets the map to nil, and assigning an entry then panics with “assignment to entry in nil map” [error-handling-20261105T141100-jay-flowers].

For Dewey learning-page properties, treat JSON re-ingested from frontmatter as untrusted: reject malformed JSON, but normalize an empty input string and literal JSON `null` to a non-nil empty map before mutation [error-handling-20261109T015624-jay-flowers]. As of PR #159, the guard was duplicated in `decodeLearningProperties`, `resolveSupersededTarget`, and `linkSuperseded`; the read-only `resolveSupersededTarget` path can omit map initialization because nil-map reads are safe [error-handling-20261109T015624-jay-flowers]. Until all three sites use the shared decoder, apply validation changes consistently across them [error-handling-20261109T015624-jay-flowers].

Fail-closed configuration readers need a different policy: explicitly reject the JSON `null` token at the root, at each value, and at each array element [error-handling-20261111T011024-jay-flowers]. Go’s decoder can accept `null` without an error, leaving a nil slice, a nil map, or a zero-initialized string unchanged; without an explicit check, inputs such as `{"agents": null}` or `[null]` can turn a refusal into a pass [error-handling-20261111T011024-jay-flowers]. Dewey’s auto-answer gate uses `isJSONNull` in `gate.go` to check the whitespace-trimmed token and tests all three positions [error-handling-20261111T011024-jay-flowers].

## Preserve error chains and review them end to end

Before flagging missing context in an outer wrapper, trace the error to the innermost store-layer wrap [error-handling-20261107T155956-jay-flowers]. In Dewey, `GetStorePage` identifies the caller’s requested name while `getPageWhere` identifies the actual queried key, so a prefixed probe can produce `look up store page "gateway": get page "compiled/gateway": ...` [error-handling-20261107T155956-jay-flowers].

When reviewing new Go error returns, search added `fmt.Errorf` calls for underlying errors formatted with `%v` where `%w` is needed to preserve the chain [error-handling-20261107T162514-jay-flowers]. Check every wrap rather than assuming nearby calls are consistent: in PR #156, `resolveSupersededTarget` used `%v` for the `store.GetPage` failure even though the properties decode failure nearby used `%w` [error-handling-20261107T162514-jay-flowers].

## Replace recovery artifacts atomically

Do not rewrite the only recovery copy in place with `os.WriteFile`: it truncates before writing, so a crash or disk-full error can leave an artifact that recovery cannot parse and will skip [error-handling-20261107T162511-jay-flowers]. Write the replacement to a temporary file in the same directory, then use `os.Rename` to replace the target atomically once the write succeeds [error-handling-20261107T162511-jay-flowers].

## Report and test partial writes

For Dewey tools that write to SQLite first and update a Markdown recovery copy second, treat a successful `UpdatePage` as the commit point: count the mutation as completed and report any subsequent backup-write failure as a structured warning, following the `supersedes_warning` pattern [error-handling-20261109T012128-jay-flowers, error-handling-20261109T012130-jay-flowers, error-handling-20261109T012132-jay-flowers]. A missing backup is not an error under the “when present” policy; an existing backup that cannot be updated because it is malformed or unwritable should produce a warning in the tool result [error-handling-20261109T012130-jay-flowers]. Stderr alone is invisible to MCP clients, and an outdated backup can silently undo the committed change when Markdown is re-ingested after loss of `graph.db` [error-handling-20261109T012128-jay-flowers, error-handling-20261109T012130-jay-flowers, error-handling-20261109T012132-jay-flowers].

At every injected failure point, assert the state of both sinks as well as the returned result, so the tests pin the intended write order, rollback behavior, or warning contract [error-handling-20261109T010607-jay-flowers]. In PR #159, a backup failure could leave `validity:stale-unverified` committed in SQLite while `fixed.anchor_drift` excluded the learning; `TestMarkStaleUnverified_Errors` missed the mismatch because it checked only that an error was returned and the count was zero [error-handling-20261109T010607-jay-flowers]. Add a handler-level test that supplies a backup without frontmatter to make `setFrontmatterKeys` fail deterministically, then assert that the structured warning is present and has the expected value; helper tests alone do not verify that the warning reaches the client [error-handling-20261109T012132-jay-flowers].

## Open Conflicts

The learnings differ on the PR attribution for the `supersedes_warning` precedent: two cite PR #146 [error-handling-20261109T012128-jay-flowers, error-handling-20261109T012130-jay-flowers]. Another cites PR #156 for the same precedent [error-handling-20261109T012132-jay-flowers].

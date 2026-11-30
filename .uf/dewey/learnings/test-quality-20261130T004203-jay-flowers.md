---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-11-30T00:42:03Z
identity: test-quality-20261130T004203-jay-flowers
tier: draft
as_of: "dewey@f41727b16c7b159df1bd39c7acf8226fa2e347d3"
---

When a production fix works around a real external-tool failure mode, encode that failure mode in the test double so the whole suite exercises the guard. In dewey PR #297 (issue #295), gh fails `pr create`/`pr edit --add-label` on labels that do not exist in the repository; the fix added ensureLabels, and fakeGH in tools/rolling_pr_test.go was extended to model exactly that semantics — a label registry populated only by `label create` or pre-seeding, consulted (and failed closed) on every `--label`/`--add-label` use. As a result, every pre-existing rolling-PR integration test (conflict labels, human-edit, closed-PR, racing create) became an implicit regression tripwire: a code path that forgets to ensure a label now fails in the fake exactly as real gh would, without any per-test assertion. The fake also keeps label-create calls out of the legacy `calls` slice (preserving existing exact-sequence assertions) while recording full order in a separate `orderedCalls` list for explicit ordering assertions. Pattern: after fixing an external-failure workaround, upgrade the double to reproduce the failure, and split call-recording so legacy sequence assertions stay stable while new ordering checks get a richer record.

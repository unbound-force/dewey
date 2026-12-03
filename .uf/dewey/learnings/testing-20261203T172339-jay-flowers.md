---
tag: testing
author: jay-flowers
category: gotcha
created_at: 2026-12-03T17:23:39Z
identity: testing-20261203T172339-jay-flowers
tier: draft
as_of: "dewey@fb935c71f153be9bf02ad8679b964a2ba1df355c"
---

When testing byte-boundary truncation of UTF-8 text, build the fixture so the cut lands mid-rune — an ASCII prefix followed by a multi-byte run — because a byte-aligned fixture never exercises the backup branch that avoids splitting a rune. Dewey's TestTruncateUTF8/TestBuildAuditPrompt_BoundsAndMissingLearnings (tools/distill_audit_test.go, #357) note this explicitly: a 12001-byte "x" + é-run fixture forces the mid-é cut, and the test asserts both the exact backup byte count and utf8.ValidString on the result. A naive ASCII-only truncation test passes even when the rune-safety loop is deleted.

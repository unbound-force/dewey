---
tag: go-testing
author: jay-flowers
category: gotcha
created_at: 2026-11-30T00:08:41Z
identity: go-testing-20261130T000841-jay-flowers
tier: draft
as_of: "dewey@1d7735f80a0dcb9b1524dc9c5067695cc64edcbe"
---

A guard that verifies write-then-reparse round-trip fidelity (serialize, re-parse with the production parser, refuse on loss) can be black-box tested by feeding input whose serialization is lossy by construction. In Go with gopkg.in/yaml.v3: a sources list holding a quoted id containing ": " (e.g. '  - "auth: x"') parses as a string, but an unquoted emitter writes '  - auth: x', which re-parses as a map-shaped sequence item and is dropped by a typed r.(string) assertion — deterministically firing the refusal. Use this shape to test otherwise-unreachable "refuse if the round trip would lose data" branches instead of leaving them as untested defensive code.

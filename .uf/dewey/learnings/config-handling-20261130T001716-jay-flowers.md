---
tag: config-handling
author: jay-flowers
category: pattern
created_at: 2026-11-30T00:17:16Z
identity: config-handling-20261130T001716-jay-flowers
tier: draft
as_of: "dewey@1d7735f80a0dcb9b1524dc9c5067695cc64edcbe"
evidence:
  - "dewey:tools/distill_config.go"
  - "dewey#298"
  - "session:4a4867ad-7327-4fd1-9383-21a18e1fb953"
---

When a Go options struct uses the zero value to mean "use the default" (dewey's GroupOptions.TieMargin), an explicitly configured zero cannot pass through the struct directly. Pattern from dewey PR #298 (distill-grouping-config): introduce an unexported negative sentinel (exactTieMargin = -1) meaning "exactly zero"; centralize zero/sentinel/default resolution in one pure helper (effectiveGroupingParams) instead of inline at each consumption site; map validated config onto options in a single apply method so the sentinel never leaks past one call site; and pin the three regimes (zero options → defaults; configured positive → pass-through; configured zero → zero) in a dedicated table test (TestEffectiveGroupingParams) independent of the config-reader tests, which validate ranges but not the options-struct semantics.

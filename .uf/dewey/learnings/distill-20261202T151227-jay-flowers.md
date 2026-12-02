---
tag: distill
author: jay-flowers
category: pattern
created_at: 2026-12-02T15:12:27Z
identity: distill-20261202T151227-jay-flowers
tier: draft
as_of: "dewey@a8fce647539312ea7965ba387cee89f40b388997"
evidence:
  - "session:uf.fix-ci-347-council"
  - "dewey:.uf/artifacts/dispatch/3b896a8c-8cd0-40e3-889d-d89cd72f9747.json"
  - "dewey:tools/distill_support_test.go"
---

Scripted synthesizer doubles make LLM verify-repair loops deterministically testable. A fake llm.Synthesizer that answers from an outs/errs script and records every prompt (tools/distill_support_test.go seqSynth) lets one small table of tests drive every arm of the synthesize → verify → repair state machine: first-pass output failure, repair success, repair failure (same bad output twice), provider failure (asserting no repair call is made), and repair-call failure. Assert on the call sequence, not just the final result: prompt count, the repair prompt's contents (previous output embedded verbatim, the exact problems listed, the change-nothing-else instruction), the Repaired audit field the caller surfaces, and that the unsupported fact is absent from the final article. Because the double returns the same scripted output for a given index, a first-pass success with a single-output double (testSynth) also implicitly proves no repair was triggered — a spurious repair re-emits the same output and fails the second verify.

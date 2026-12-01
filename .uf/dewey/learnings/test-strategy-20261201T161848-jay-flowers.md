---
tag: test-strategy
author: jay-flowers
category: pattern
created_at: 2026-12-01T16:18:48Z
identity: test-strategy-20261201T161848-jay-flowers
tier: draft
as_of: "dewey@609db3ebeca6da3967ace0c9ee1e47533b22a6a3"
evidence:
  - "dewey#332"
  - "dewey:.uf/artifacts/dispatch/28c018e0-72bb-4ee9-85df-a51ae2d235c3.json"
---

To test a prompt-in/prompt-out LLM contract deterministically, pair a recording double with an echo double and assert negatively on what must NOT reach the prompt. Dewey PR #332's distill_synthesis tests: testSynth echoes the prompt's structured inputs (parses the <learning id="..."> tags it finds and emits one cited line each) so the happy path exercises real verification logic, and testSynth{out:...}/testSynth{err:...} drive specific output shapes and provider failures. The negative assertions are the load-bearing ones: a held learning must not appear in the prompt, a sanitization-dropped member's poison text must not appear, an already-cited learning must not be re-sent. The echo double also doubles as a prompt-format canary — when the tag grammar changes, the echo stops producing citations and verification fails loudly instead of tests silently passing against a stale contract.

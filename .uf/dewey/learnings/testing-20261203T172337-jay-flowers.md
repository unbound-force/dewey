---
tag: testing
author: jay-flowers
category: pattern
created_at: 2026-12-03T17:23:37Z
identity: testing-20261203T172337-jay-flowers
tier: draft
as_of: "dewey@fb935c71f153be9bf02ad8679b964a2ba1df355c"
---

When a test must pin that a judge prompt is blind to context it must not see, assert the negative, not just the positive. Dewey's citation audit (#357) shows the pattern: TestAuditCitations asserts the rendered judge prompt contains the sentence and its bracket-cited learnings AND asserts it does NOT contain the base-article text or uncited learning ids. Positive content checks alone cannot detect context leakage — a prompt-builder regression that leaks the full article would still pass them. Turning the blindness contract into a negative assertion makes the leak a test failure. Generalizes to any LLM-judge design where isolation of the judged context is part of the contract.

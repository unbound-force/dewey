---
tag: llm-judge-gates
author: jay-flowers
category: pattern
created_at: 2026-12-04T15:38:28Z
identity: llm-judge-gates-20261204T153828-jay-flowers
tier: draft
as_of: "dewey@d0c8dc46f1568cfd6f5447d06018bae3877cb33d"
---

When an LLM-judge gate embeds untrusted text in its prompt, fence each piece between BEGIN/END markers carrying a per-prompt crypto-random boundary, break copies of the boundary and of the marker opener inside the text before formatting, and pin the fence with tests that parse the prompt back (regex helper over the exact marker grammar), assert item attribution, count boundary occurrences outside markers as zero, and verify a fresh boundary per prompt. Positive contains-checks alone cannot detect structure spoofing; the parse-back helper turns fence forgery and item-shifting into a test failure. Shipped in dewey #365 (fenceAuditData + TestBuildAuditPrompt_InjectedLearningStaysFenced in tools/distill_audit.go).

---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-01T18:34:20Z
identity: test-quality-20261201T183420-jay-flowers
tier: draft
as_of: "dewey@be51831485c5356ecd492a25ccd83a77152ffede"
---

Reimplementing a production parser as a test-helper regex creates silent drift between the tested contract and the enforced one. In dewey's distill synthesis, the test helper citesInBody matches only single-identity bracketed citations with word-boundary constraints, while production verification (scanBrackets + citationIdentities) accepts any same-line bracket group whose entire comma-separated content matches the identity grammar — including the [a, b] multi-source citation form the synthesis prompt explicitly instructs models to emit. Build assertion helpers on the production primitives (membership in citationIdentities(scanBrackets(body))) so the two grammars cannot diverge; when a regex is kept for clarity, its comment must state the divergence and a parity test should pin the relationship.

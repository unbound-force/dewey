---
tag: llm-judge-gates
author: jay-flowers
category: gotcha
created_at: 2026-12-04T15:38:30Z
identity: llm-judge-gates-20261204T153830-jay-flowers
tier: draft
as_of: "dewey@d0c8dc46f1568cfd6f5447d06018bae3877cb33d"
---

A "fails closed" claim about an LLM judge's verdict is untestable unless code forces the outcome. When the correct verdict is deterministically computable from inputs the code already holds — e.g., a citation-audit unit whose cited learnings were all withheld as sanitizer-flagged, where "no evidence shown" means UNSUPPORTED under the rubric's own definition — enforce it structurally (force the verdict or set the hold) and test it with a fake judge replying the wrong well-formed verdict. Otherwise the documentation promises a gate property that only judge compliance delivers: in dewey's audit, Holds() requires Unsupported>0 or Error, so a well-formed PARTIAL on a no-evidence unit would merge, and no test can notice when the claim stops being true. Found reviewing dewey #368.

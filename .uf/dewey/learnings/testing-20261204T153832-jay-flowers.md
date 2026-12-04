---
tag: testing
author: jay-flowers
category: gotcha
created_at: 2026-12-04T15:38:32Z
identity: testing-20261204T153832-jay-flowers
tier: draft
as_of: "dewey@d0c8dc46f1568cfd6f5447d06018bae3877cb33d"
---

Tightening a validation ladder with an exact-count check (len(results) == n) silently kills downstream coverage checks: n results, each in range and duplicate-free, fill every slot by pigeonhole, so the end-of-loop "missing entry" branch becomes unreachable while a test case named for it still passes via the earlier check. When adding a count validation to an existing ladder, re-derive which later branches remain reachable and remove or explicitly comment the dead ones. Found in dewey's parseAuditVerdicts (PR #368): the new len(got) != n rejection made the missing-item tail check dead code.

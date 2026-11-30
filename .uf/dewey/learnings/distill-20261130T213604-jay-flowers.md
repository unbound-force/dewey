---
tag: distill
author: jay-flowers
category: gotcha
created_at: 2026-11-30T21:36:04Z
identity: distill-20261130T213604-jay-flowers
tier: draft
as_of: "dewey@40b5963ffd28f7a572457f9c0f61cdeab767481b"
---

tools-package distill tests whose fixture vaults are bare t.TempDir() clones inherit the machine's global dewey config through ReadDistillGroupingConfig's global fallback (~/.config/dewey/config.yaml, per-vault-then-global resolution). A global `distill.min_theme_size` (observed: 3) defers small themes and fails grouping-count assertions (e.g. TestDistillRun_RoundTrip's `Grouped == 3`) on that machine while CI stays green — the pre-flight on quick/distill-backlog-from-replay-test reproduced 6 such tools/distill failures identically on base. Tests that assert only staleness/refusal behavior and avoid grouping counts (e.g. TestDistillRun_BacklogFromReplayed) are insensitive by construction. When a fixture needs deterministic grouping, write a `.uf/dewey/config.yaml` with a pinned `distill:` section into the fixture vault to shadow the global file.

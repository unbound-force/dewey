---
tag: config-resolution
author: jay-flowers
category: pattern
created_at: 2026-11-29T22:26:44Z
identity: config-resolution-20261129T222644-jay-flowers
tier: draft
as_of: "unbound-force/dewey@15e62535717e8d2fa7a13ad2335f4a446248c539"
evidence:
  - "unbound-force/dewey:tools/distill_config_test.go"
  - "unbound-force/dewey#298"
  - "session:b6622e0b-1cbf-45c9-81ac-b780dfe1c2e9"
---

When a layered config resolver's contract is "an invalid value falls back to the built-in default, never to a lower-precedence file," the decisive test plants a VALID value at the lower precedence level and asserts it does not rescue the invalid higher-precedence value. Omitting the lower-precedence file cannot distinguish "fell back to default" from "fell through to global," so the fallback semantics stay unverified. Demonstrated in tools/distill_config_test.go (dewey #298): every ValidationFallback case writes a valid global config (0.9, 0.2) beside the invalid vault value and asserts the built-in defaults win.

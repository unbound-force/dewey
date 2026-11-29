---
tag: test-doubles
author: jay-flowers
category: pattern
created_at: 2026-11-29T21:14:11Z
identity: test-doubles-20261129T211411-jay-flowers
tier: draft
as_of: "dewey@552b1a3ac74d2c217de7fbae616a483f6661aa74"
---

When extending a shared test double that asserts on an ordered call log (e.g. fakeGH.calls in dewey's tools package), record new call types in dedicated fields (createArgs, labelsCreated) instead of appending to the generic log: existing call-sequence assertions (e.g. gh.calls == [list, create]) keep passing unchanged, and each new behavior gets its own assertion surface. Applied when gh label create was added alongside pr list/create/edit for the distill rolling-PR tests — the count-based create assertions in the cancellation tests stayed valid because label calls never entered the log.

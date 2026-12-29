---
description: "Shared action verdict, value reason and effort definitions for all Divisor Council personas."
---
<!-- scaffolded by uf vdev -->

# Action Convention Pack

This pack defines the action verdict every Divisor Council
finding carries next to its severity. Severity says how bad
a problem is; the action says whether acting on it is worth
the cost in this change's context. Severity definitions stay
in `severity.md` and are not changed by this pack.

Every finding submitted through `submit_review_findings`
MUST carry three fields:

- `action`: `act-now`, `defer` or `dont-act`
- `value_reason`: one line, at most 200 characters, naming
  the context that decided the action
- `effort`: `S`, `M` or `L`

The action never changes the merge verdict: that is still
derived from severity alone.

## Actions

### act-now

**Definition**: Fix it in this PR, or before the next
release. The value is clear and the cost is justified now.

**Use when**: the defect will reach users, break a caller,
mislead a reader of this change, or gets harder to fix once
merged.

**Example**: a MEDIUM finding that a new flag is not read
by the one code path that needs it; `value_reason`: "flag
is the feature this PR adds; without it the PR does nothing
for --dry-run users".

### defer

**Definition**: Worth fixing, not in this change. File it
and move on.

**Use when**: the fix is real but outside the PR's scope,
needs its own design, or touches code the PR does not.

**Example**: a LOW finding that a neighbouring helper
duplicates the new one; `value_reason`: "real duplication
but the old helper has 9 callers outside this PR; merge
them in a refactor PR".

### dont-act

**Definition**: The cost of acting exceeds the value in this
context. The finding is recorded and answered, not filed.

**Use when**: the concern is theoretical for this code, the
code is test-only or throwaway, the fix adds more risk or
churn than it removes, or project convention already
accepts the pattern.

**Example**: a LOW finding that a test helper ignores an
error from `os.Remove` on a `t.TempDir()` path;
`value_reason`: "temp dir is removed by the test harness;
handling the error adds noise and catches nothing".

## Severity Floors

| Severity | Allowed actions |
|----------|-----------------|
| CRITICAL | `act-now` only |
| HIGH | `act-now` or `defer` |
| MEDIUM | any |
| LOW | any |

The submit tool rejects a CRITICAL finding that is not
`act-now` and a HIGH finding that is `dont-act`. If a
finding seems not worth acting on, reconsider its severity
against `severity.md` rather than its action.

## Value Reason

`value_reason` MUST name the context that decided the
action: who or what is affected, how often, or what the fix
would cost. It MUST NOT restate the finding or its severity.
Keep it to one line of at most 200 characters.

## Effort

| Effort | Meaning |
|--------|---------|
| S | Under an hour, one place |
| M | A few files, or a new test |
| L | A design change, or many call sites |

Effort is the cost of the fix the finding recommends, not
of the investigation that found it.

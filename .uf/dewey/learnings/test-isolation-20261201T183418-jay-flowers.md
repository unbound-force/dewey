---
tag: test-isolation
author: jay-flowers
category: pattern
created_at: 2026-12-01T18:34:18Z
identity: test-isolation-20261201T183418-jay-flowers
tier: draft
as_of: "dewey@be51831485c5356ecd492a25ccd83a77152ffede"
---

When a Go package's handlers resolve configuration from a machine-global file (e.g. $XDG_CONFIG_HOME/dewey/config.yaml), the package's tests are only hermetic in CI: a developer's real global config silently changes what fixtures group, synthesize, or hold, producing a failure that reproduces on exactly one machine while CI stays green. Fix it at the package level with a TestMain that points the env var at an empty temp dir for the whole test binary: os.Setenv before m.Run, and route the exit code through a helper that returns m.Run()'s value so the temp-dir cleanup defer executes before TestMain calls os.Exit (os.Exit skips defers when called on m.Run() directly). Tests that need a global setting override it with t.Setenv, which restores the isolated value on cleanup and composes safely because parallel tests stay paused while sequential tests run.

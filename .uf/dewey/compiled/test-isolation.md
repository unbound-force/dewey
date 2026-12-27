---
topic: test-isolation
tier: draft
compiled_at: 2026-12-27T23:41:05Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-isolation-20261107T164834-jay-flowers
  - test-isolation-20261107T171333-jay-flowers
  - test-isolation-20261107T171635-jay-flowers
  - test-isolation-20261107T171637-jay-flowers
  - test-isolation-20261107T171638-jay-flowers
  - test-isolation-20261107T173435-jay-flowers
  - test-isolation-20261107T173440-jay-flowers
  - test-isolation-20261201T161835-jay-flowers
  - test-isolation-20261201T173151-jay-flowers
  - test-isolation-20261201T183418-jay-flowers
---

# test-isolation

## Isolate configuration at the fixture boundary

When a Dewey doctor test asserts resolved provider or model values, audit every environment variable honored by `ReadEmbeddingConfig` and `ReadSynthesisConfig`, and clear them in the shared fixture rather than in individual tests [test-isolation-20261107T164834-jay-flowers, test-isolation-20261107T171333-jay-flowers].

`embed.ReadEmbeddingConfig` applies `DEWEY_EMBEDDING_MODEL` over the vault’s `config.yaml` when `runDoctorChecks` reads the config, so clearing only endpoint overrides can leave `TestDoctorCmd_EmbeddingVertexConfigured` and `TestDoctorCmd_EmbeddingGatewayConfigured` failing on a developer’s machine [test-isolation-20261107T164834-jay-flowers, test-isolation-20261107T171333-jay-flowers]. The shared `newGatewayDoctorVault` helper now clears `DEWEY_EMBEDDING_ENDPOINT`, `DEWEY_EMBEDDING_MODEL`, `DEWEY_SYNTHESIS_ENDPOINT`, `DEWEY_GENERATION_MODEL`, and `OLLAMA_HOST`, and points `XDG_CONFIG_HOME` at an empty `t.TempDir()` to isolate user-global config [test-isolation-20261107T171333-jay-flowers].

## Isolate user-global config across handler tests

When an existing MCP handler gains a user-global config read, audit every test that reaches it, not just the tests with new assertions: a test that ignores the setting today can become machine-dependent as soon as it asserts on citations, held counts, or summary fields [test-isolation-20261201T161835-jay-flowers, test-isolation-20261201T173151-jay-flowers].

In Dewey PR #332, the `rolling_pr` handler began reading `max_new_per_theme` through `ReadDistillGroupingConfig`; the tests with new assertions redirected `XDG_CONFIG_HOME`, but `TestDistillRun_RoundTrip` and its siblings in `distill_run_test.go` still reached the developer’s real config [test-isolation-20261201T161835-jay-flowers, test-isolation-20261201T173151-jay-flowers]. Centralize isolation in a shared fixture such as `distillRunFixture` or `initRollingPRFixture`, or pin the relevant values in a `distill:` section in fixture vaults [test-isolation-20261201T161835-jay-flowers].

If global config reads are common across the package, use `TestMain` to set `XDG_CONFIG_HOME` to an empty temporary directory before `m.Run` [test-isolation-20261201T183418-jay-flowers]. Have a helper own the directory and defer its cleanup, then return `m.Run()`’s exit code to `TestMain` so cleanup runs before `os.Exit`, which skips defers [test-isolation-20261201T183418-jay-flowers]. Tests that need a different global config can override the isolated directory with `t.Setenv` in a sequential test; cleanup restores the package-wide value before parallel tests resume [test-isolation-20261201T183418-jay-flowers].

## Audit existing callers when constructor defaults gain side effects

A new constructor default that shells out, uses the network, or walks the filesystem can make existing tests depend on the runner without any changes to those tests [test-isolation-20261107T173435-jay-flowers, test-isolation-20261107T173440-jay-flowers]. In Dewey PR #156, `NewLearning` began defaulting to `productionAsOfResolver(vaultPath)`, causing existing `StoreLearning` tests in `learning_test.go`, `server_test.go`, and `integration_test.go` to invoke Git against temporary directories even though those tests did not assert on the result [test-isolation-20261107T173435-jay-flowers, test-isolation-20261107T173440-jay-flowers].

Before merging such a change, search existing `*_test.go` constructor calls and apply the documented disabling option, such as `WithAsOfResolver(nil)`, wherever the test can reach the side effect; leave empty-path cases alone only if they return before the probe [test-isolation-20261107T173435-jay-flowers, test-isolation-20261107T173440-jay-flowers]. Use injected stubs to test behavior that depends on the resolver, and cover the real production default separately with a temporary Git repository, a `testing.Short()` guard, and an `exec.LookPath` availability check [test-isolation-20261107T173435-jay-flowers, test-isolation-20261107T173440-jay-flowers].

## Guard external tools before dependent assertions

Put an external-tool availability guard before the first assertion whose code path can invoke the tool, not merely before fixture setup that invokes it directly [test-isolation-20261107T171635-jay-flowers, test-isolation-20261107T171637-jay-flowers, test-isolation-20261107T171638-jay-flowers]. Assertions that provably return before any subprocess, such as an empty-vault-path check, can stay above the guard [test-isolation-20261107T171635-jay-flowers, test-isolation-20261107T171637-jay-flowers, test-isolation-20261107T171638-jay-flowers].

In Dewey PR #156, `TestProductionAsOfResolver` asserted that a non-repository directory produced an error before checking `exec.LookPath("git")` [test-isolation-20261107T171635-jay-flowers, test-isolation-20261107T171637-jay-flowers, test-isolation-20261107T171638-jay-flowers]. On a runner without Git, the assertion passed for the wrong reason: `productionAsOfResolver` exposed both a missing executable and a non-repository directory as a non-nil error, and the later guard skipped the remaining checks [test-isolation-20261107T171635-jay-flowers, test-isolation-20261107T171637-jay-flowers, test-isolation-20261107T171638-jay-flowers]. When an assertion checks only that an error is non-nil, ask whether a missing tool, a different `PATH`, or a permissions problem could satisfy it instead; guard the prerequisite before the assertion or check for an error that distinguishes the intended failure [test-isolation-20261107T171635-jay-flowers].

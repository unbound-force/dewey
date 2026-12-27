---
topic: test-architecture
tier: draft
compiled_at: 2026-12-27T23:40:08Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-architecture-20261105T164511-jay-flowers
  - test-architecture-20261107T190425-jay-flowers
  - test-architecture-20261107T190434-jay-flowers
  - test-architecture-20261111T020812-jay-flowers
  - test-architecture-20261111T020813-jay-flowers
  - test-architecture-20261111T201338-jay-flowers
---

# test-architecture

## Round-trip tests for durable formats

Test a durable serialized format by running the real writer and recovery reader in one test: separate writer-output and reader-fixture tests can both stay green after one side renames a key and updates its own expectations, even though recovery now silently drops the field [test-architecture-20261105T164511-jay-flowers]. In dewey PR #156, `tools/learning_temporal.go` writes keys as string literals and `learningFrontmatter` reads them through YAML struct tags; Go requires literal struct tags, so sharing constants cannot protect this seam [test-architecture-20261105T164511-jay-flowers].

When the recovery reader is unexported in `main`, put the test in `main_test.go` and drive the writer from there: `main` can import `tools`, but `tools` cannot import `main` [test-architecture-20261105T164511-jay-flowers]. Call `tools.NewLearning(...).StoreLearning`, close the store, then run `reIngestLearnings` into a fresh store to exercise the path that preserves learnings after `graph.db` is deleted [test-architecture-20261105T164511-jay-flowers]. Compare every recovered field with the original input, including the `superseded_by` backlink written by `setFrontmatterKeys`, and compare the actual elements of lists such as `evidence`, not just their lengths [test-architecture-20261105T164511-jay-flowers].

## Test fallbacks through the code that owns them

For consumer tests of live read-through or bare-name resolution, use a real store-backed vault client: `mockBackend` implements `backend.Backend` directly and never exercises the vault client's store fallback [test-architecture-20261107T190425-jay-flowers]. The `newBareNameStoreClient` pattern in `tools/navigate_tool_test.go` uses a `t.TempDir()` vault directory, a `store.New(":memory:")` store, and `vault.New(dir, vault.WithStore(s))` followed by `c.Load()`; seed rows directly in the store to exercise resolution of store-only pages [test-architecture-20261107T190425-jay-flowers].

When the spec requires shared resolution but the result cannot show whether it ran, verify the two paths against the tool's source and document why they are indistinguishable in the test file rather than adding an implementation-coupled test [test-architecture-20261107T190434-jay-flowers]. In `bulk_update_properties`, a missed read produces no blocks and puts the store-only page on the failed list, while a resolved read reaches an `UpdateBlock` refusal and puts the page on the same list [test-architecture-20261107T190434-jay-flowers].

## Exercise defaults without mutating the environment

Inject `configDir`, `workDir`, and `lookupEnv` through `gateOptions`, with empty values falling back to normal environment resolution; this let dewey's `gate auto-answer` cover a 25-case pass, refuse, and fail-closed matrix with `t.TempDir` isolation and no `t.Setenv` calls or working-directory changes [test-architecture-20261111T020812-jay-flowers]. Explicit directory overrides bypass the fallback logic used by real CLI invocations, so add at least one end-to-end test per successful fallback that leaves the directory override empty and supplies the environment through the injected lookup, covering both `XDG` to `/opencode` and `HOME` to `/.config/opencode` [test-architecture-20261111T020812-jay-flowers].

## Test policy content, not just copy parity

Byte-identity tests between tracked Markdown policy files and their shipped string-literal mirrors catch mismatches, but a coordinated edit can change the policy without failing CI [test-architecture-20261111T020813-jay-flowers]. Pair parity checks with structural assertions for changes that could fail open: parse the frontmatter to pin the exact tool-flag structure and permission denials, and check that the mandatory section names the command it requires [test-architecture-20261111T020813-jay-flowers].

Likewise, set equality across a frontmatter tools map, a prompt-text list, and an embedded scaffold cannot catch a stale or misspelled name shared by all three; the host-level glob can still deny the real tool [test-architecture-20261111T201338-jay-flowers]. Anchor the allowlist to the authoritative registry by deriving registered names mechanically and checking that every allowlisted name resolves; in dewey, `registeredMCPToolNames` in `cli_test.go` derives the names from the MCP tool registrations in `server.go` [test-architecture-20261111T201338-jay-flowers]. Pin the exact key set and use an order-preserving `yaml.Node` parse to assert that deny-all precedes the explicit allows, as in `TestCuratorAgent_FrontmatterToolAllowlist` [test-architecture-20261111T201338-jay-flowers].

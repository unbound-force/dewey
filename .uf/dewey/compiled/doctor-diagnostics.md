---
topic: doctor-diagnostics
tier: draft
compiled_at: 2026-12-27T23:29:35Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - doctor-diagnostics-20261107T171318-jay-flowers
  - doctor-diagnostics-20261107T171321-jay-flowers
  - doctor-diagnostics-20261107T171334-jay-flowers
---

# doctor-diagnostics

## Offline provider validation

Dewey doctor validates provider configuration by calling `embed.NewEmbedderFromConfig` or `llm.NewSynthesizerFromConfig`, reporting any constructor error, and discarding the instance without calling `Available()` [doctor-diagnostics-20261107T171318-jay-flowers]. Follow this constructor-only contract when adding diagnostics for a new provider [doctor-diagnostics-20261107T171318-jay-flowers].

For Vertex embeddings, `embed.NewEmbedderFromConfig` checks the project and region, and `NewVertexEmbedder` checks the model and builds an `http.Client` without dialing [doctor-diagnostics-20261107T171321-jay-flowers]. OAuth token acquisition is deferred to request time through `defaultGetToken`, so doctor and its tests need neither GCP credentials nor network access (Constitution IV) [doctor-diagnostics-20261107T171321-jay-flowers]. Calling `Available()` would break that guarantee: on Vertex it invokes the lazy `tokenFn`, which calls `google.FindDefaultCredentials` and can attempt GCE metadata-server discovery, while on Ollama and gateway providers it performs live HTTP probes [doctor-diagnostics-20261107T171318-jay-flowers].

## Provider-specific output

Mirror the Vertex branches in `cli.go` (`Synthesis Layer` case `"vertex"` and `printVertexEmbeddingChecks`): show `(model via provider)` in the section header, then validate configuration through the factory [doctor-diagnostics-20261107T171321-jay-flowers]. On failure, report FAIL as `incomplete: <err>`, preserving the constructor error verbatim so the missing field is named; on success, report PASS with `field=value` pairs [doctor-diagnostics-20261107T171318-jay-flowers, doctor-diagnostics-20261107T171321-jay-flowers]. Do not run Ollama reachability checks or show `ollama pull` fix hints for non-Ollama providers [doctor-diagnostics-20261107T171321-jay-flowers].

## Provider-routing regression tests

Scope assertions to the relevant output section rather than the whole command: `embeddingLayerSection` in `cli_test.go` slices from `Embedding Layer` up to `Synthesis Layer` [doctor-diagnostics-20261107T171334-jay-flowers]. Assert that the header names the expected provider and that the section contains the exact `project=X region=Y model=Z` substring, then assert that the lowercased section contains no `ollama` mention [doctor-diagnostics-20261107T171334-jay-flowers]. This catches issue #143 regressions in which Ollama reachability checks or `ollama pull` hints leak into another provider’s diagnostics [doctor-diagnostics-20261107T171334-jay-flowers].

The slice also includes the `Embedding count` fix-hint block, so the negative assertion depends on that block continuing to choose hints based on the configured provider [doctor-diagnostics-20261107T171321-jay-flowers, doctor-diagnostics-20261107T171334-jay-flowers]. Use the same scoped positive and negative assertions for other provider-specific sections [doctor-diagnostics-20261107T171334-jay-flowers].

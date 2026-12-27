---
topic: dewey-doctor
tier: draft
compiled_at: 2026-12-27T23:28:56Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - dewey-doctor-20261107T155429-jay-flowers
  - dewey-doctor-20261107T155430-jay-flowers
  - dewey-doctor-20261107T155435-jay-flowers
  - dewey-doctor-20261107T155436-jay-flowers
  - dewey-doctor-20261107T164819-jay-flowers
  - dewey-doctor-20261107T164820-jay-flowers
  - dewey-doctor-20261107T164833-jay-flowers
  - dewey-doctor-20261107T200425-jay-flowers
  - dewey-doctor-20261107T200428-jay-flowers
  - dewey-doctor-20261107T200431-jay-flowers
  - dewey-doctor-20261107T200432-jay-flowers
  - dewey-doctor-20261107T204611-jay-flowers
  - dewey-doctor-20261107T204620-jay-flowers
---

# dewey-doctor

## Provider diagnostic contract

In `cli.go`, `runDoctorChecks` validates provider configuration through `embed.NewEmbedderFromConfig` for the Embedding Layer and `llm.NewSynthesizerFromConfig` for the Synthesis Layer [dewey-doctor-20261107T155429-jay-flowers, dewey-doctor-20261107T155430-jay-flowers]. Factory construction makes no network calls, so a passing `config` check means the configuration is complete, not that the provider is reachable or that credentials work [dewey-doctor-20261107T155430-jay-flowers, dewey-doctor-20261107T164819-jay-flowers].

Keep live reachability and model checks via `ensureOllama` on Ollama-backed branches, and never send a non-Ollama provider through those checks or give it an `ollama pull` hint [dewey-doctor-20261107T164819-jay-flowers, dewey-doctor-20261107T164833-jay-flowers]. Issue #143 fixed that routing bug for Vertex embedding, which had received a misleading `ollama pull text-embedding-005` hint [dewey-doctor-20261107T164819-jay-flowers]. Keep the no-network rule specific to Vertex diagnostics: the OpenAI-compatible gateway branch can legitimately probe `/models` over HTTP [dewey-doctor-20261107T204611-jay-flowers].

## Vertex checks and output

The Synthesis Layer’s Vertex branch is the reference for `printVertexEmbeddingChecks`: route Vertex through its own provider case, show the header `(<model> via vertex)`, and emit a `config` check [dewey-doctor-20261107T164820-jay-flowers, dewey-doctor-20261107T164833-jay-flowers, dewey-doctor-20261107T200431-jay-flowers]. On success, show `project=… region=… model=…`; on factory error, show `incomplete: <err>` and preserve the field name in the error, such as `vertex embedding provider requires project` [dewey-doctor-20261107T155430-jay-flowers, dewey-doctor-20261107T164820-jay-flowers].

Do not call `VertexEmbedder.Available()` from doctor: it invokes the lazy `tokenFn`, which uses `google.FindDefaultCredentials` and can contact the GCE metadata server [dewey-doctor-20261107T204611-jay-flowers]. With factory-only validation, Vertex configuration checks do not depend on ambient credentials from `GOOGLE_APPLICATION_CREDENTIALS`, gcloud ADC, or GCE metadata [dewey-doctor-20261107T155429-jay-flowers]. To verify the no-network requirement in DVE-FR-001, trace the full constructor chain: `embed.NewEmbedderFromConfig` rejects missing project or region, and `NewVertexEmbedder` rejects a missing model, builds the client without I/O, and defers credential discovery until an embedding request [dewey-doctor-20261107T200428-jay-flowers, dewey-doctor-20261107T204620-jay-flowers].

## Hermetic tests and documentation

Use `newGatewayDoctorVault` to isolate the vault with `t.TempDir` and `XDG_CONFIG_HOME` and clear endpoint and Ollama overrides so tests do not depend on a local Ollama instance [dewey-doctor-20261107T164819-jay-flowers]. Clear every environment variable consulted by `embed.ReadEmbeddingConfig` when testing configuration completeness; the doctor fixture clears `DEWEY_EMBEDDING_MODEL`, `DEWEY_EMBEDDING_ENDPOINT`, `DEWEY_SYNTHESIS_ENDPOINT`, `DEWEY_GENERATION_MODEL`, and `OLLAMA_HOST` [dewey-doctor-20261107T200425-jay-flowers, dewey-doctor-20261107T200432-jay-flowers]. In particular, `DEWEY_EMBEDDING_MODEL` overrides `embedding.model` in `config.yaml`, so an ambient value can fill in a deliberately missing model or change the model shown in output [dewey-doctor-20261107T200425-jay-flowers, dewey-doctor-20261107T200432-jay-flowers].

`doctorCounter.printCheck` renders status as an emoji beside the padded check name, not as literal `PASS`, `FAIL`, or `WARN` text [dewey-doctor-20261107T155436-jay-flowers]. Assert the emoji and label together, such as `❌ config` or `✅ credential`, as in `TestDoctorCmd_SynthesisOpenAICompatibleMissingCredential`; payload-only assertions do not verify the status marker [dewey-doctor-20261107T155436-jay-flowers].

When doctor behavior changes, update the per-layer checks paragraph under `### dewey doctor` in `README.md` [dewey-doctor-20261107T155435-jay-flowers]. Preserve the scope of the synthesis-layer parenthetical, which says only Ollama availability is probed and Vertex and OpenAI-compatible gateways are checked for configuration completeness, and document that issue #143 made Vertex embedding configuration-completeness-only as well [dewey-doctor-20261107T155435-jay-flowers].
